package starrocks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"polarisdata/pkg/plugin"
	"polarisdata/pkg/resource"
)

type Manager struct {
	name        string
	client      *resource.K8sClient
	values      *resource.Values
	applyEng    *resource.ApplyEngine
	manifests   string
	kubeconfig  string
}

type Option func(*Manager)

func WithManifestsDir(dir string) Option {
	return func(m *Manager) {
		m.manifests = dir
	}
}

func (m *Manager) SetClient(client interface{}) {
	if c, ok := client.(*resource.K8sClient); ok {
		m.client = c
		m.applyEng = resource.NewApplyEngine(c, false)
	}
}

func (m *Manager) ensureClient() error {
	if m.client != nil {
		return nil
	}
	if m.kubeconfig == "" {
		return fmt.Errorf("k8s client not initialized: no kubeconfig provided, please configure cluster connection before deploying")
	}
	client, err := resource.NewK8sClientFromContent(m.kubeconfig)
	if err != nil {
		client, err = resource.NewK8sClient(m.kubeconfig)
		if err != nil {
			return fmt.Errorf("create k8s client: %w", err)
		}
	}
	m.client = client
	m.applyEng = resource.NewApplyEngine(client, false)
	return nil
}

func NewManager(kubeconfig string, values *resource.Values, opts ...Option) (*Manager, error) {
	v := values
	if v == nil {
		v = &resource.Values{Namespace: "polarisdata", Version: "3.2.2", Replicas: 3}
	} else if v.Version == "latest" || v.Version == "3.2.2" {
		v2 := *v
		v2.Version = "3.2.2"
		v = &v2
	}
	m := &Manager{
		name:      "starrocks",
		values:    v,
		kubeconfig: kubeconfig,
	}

	for _, opt := range opts {
		opt(m)
	}

	if m.manifests == "" {
		_, filename, _, _ := runtime.Caller(0)
		m.manifests = filepath.Join(filepath.Dir(filename), "..", "..", "manifests", "starrocks")
	}

	client, err := resource.NewK8sClient(kubeconfig)
	if err == nil {
		m.client = client
		m.applyEng = resource.NewApplyEngine(client, false)
	}

	return m, nil
}

func (m *Manager) Name() string {
	return m.name
}

func (m *Manager) GetResourceDefs() []plugin.ResourceDef {
	return []plugin.ResourceDef{
		{
			Name:       "crd",
			FilePath:   filepath.Join(m.manifests, "crd"),
			DependsOn:  nil,
			ReadyCheck: &plugin.ReadyCheckConfig{},
		},
		{
			Name:      "namespace",
			FilePath:  filepath.Join(m.manifests, "operator", "namespace.yaml"),
			DependsOn: nil,
		},
		{
			Name:      "service-account",
			FilePath:  filepath.Join(m.manifests, "operator", "service-account.yaml"),
			DependsOn: []string{"namespace"},
		},
		{
			Name:      "cluster-role",
			FilePath:  filepath.Join(m.manifests, "operator", "cluster-role.yaml"),
			DependsOn: []string{"namespace"},
		},
		{
			Name:       "operator",
			FilePath:   filepath.Join(m.manifests, "operator", "deployment.yaml"),
			DependsOn:  []string{"service-account", "cluster-role"},
			ReadyCheck: &plugin.ReadyCheckConfig{},
		},
		{
			Name:      "instance",
			FilePath:  filepath.Join(m.manifests, "instance"),
			DependsOn: []string{"crd", "operator"},
		},
	}
}

func (m *Manager) loadResources() (map[string][]*unstructured.Unstructured, error) {
	defs := m.GetResourceDefs()
	resources := make(map[string][]*unstructured.Unstructured)

	for _, def := range defs {
		var objs []*unstructured.Unstructured
		var err error

		stat, statErr := os.Stat(def.FilePath)
		if statErr == nil && stat.IsDir() {
			objs, err = resource.LoadDir(def.FilePath, m.values)
		} else {
			objs, err = resource.LoadFile(def.FilePath, m.values)
		}
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", def.Name, err)
		}
		resources[def.Name] = objs
	}

	return resources, nil
}

func (m *Manager) Install(ctx context.Context) error {
	resources, err := m.loadResources()
	if err != nil {
		return fmt.Errorf("load resources: %w", err)
	}

	defs := m.GetResourceDefs()

	if err := m.applyEng.Apply(ctx, defs, resources); err != nil {
		return fmt.Errorf("apply resources: %w", err)
	}

	checker := resource.NewHealthChecker(m.client)
	for _, def := range defs {
		if def.ReadyCheck != nil {
			resList := resources[def.Name]
			for _, obj := range resList {
				if err := checker.WaitReady(ctx, obj, def.ReadyCheck); err != nil {
					return fmt.Errorf("wait ready %s: %w", def.Name, err)
				}
			}
		}
	}

	return nil
}

func (m *Manager) Upgrade(ctx context.Context, opts plugin.UpgradeOptions) error {
	if opts.Version != "" {
		m.values.Version = opts.Version
	}
	return m.Install(ctx)
}

func (m *Manager) GetStatus(ctx context.Context) (*plugin.ComponentStatus, error) {
	if err := m.ensureClient(); err != nil {
		return nil, err
	}
	resources, err := m.loadResources()
	if err != nil {
		return nil, fmt.Errorf("load resources: %w", err)
	}

	var statuses []plugin.ResourceStatus
	for name, objs := range resources {
		for _, obj := range objs {
			s := plugin.ResourceStatus{Name: name, Kind: obj.GetKind()}
			live, err := m.client.Get(ctx, obj)
			if err != nil {
				s.Reason = fmt.Sprintf("not found: %v", err)
			} else if resource.IsResourceReady(live) {
				s.Ready = true
			} else {
				s.Reason = "not ready"
			}
			statuses = append(statuses, s)
		}
	}

	phase := plugin.PhaseRunning
	for _, s := range statuses {
		if !s.Ready {
			phase = plugin.PhaseFailed
			break
		}
	}

	instanceObj, err := m.findStarRocksCluster(ctx)
	if err == nil && instanceObj != nil {
		phaseStr, _, _ := unstructured.NestedString(instanceObj.Object, "status", "phase")
		switch phaseStr {
		case "Running":
			phase = plugin.PhaseRunning
		case "Failed":
			phase = plugin.PhaseFailed
		case "":
			phase = plugin.PhaseInstalling
		}
	}

	return &plugin.ComponentStatus{
		Name:      m.Name(),
		Phase:     phase,
		Resources: statuses,
	}, nil
}

func (m *Manager) Scale(ctx context.Context, replicas int32) error {
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(schema.GroupVersionKind{
		Group:   "starrocks.com",
		Version: "v1",
		Kind:    "StarRocksCluster",
	})
	obj.SetName("starrocks-cluster")
	obj.SetNamespace(m.values.Namespace)

	existing, err := m.client.Get(ctx, obj)
	if err != nil {
		return fmt.Errorf("get starrocks cluster: %w", err)
	}

	if err := unstructured.SetNestedField(existing.Object, int64(replicas), "spec", "starRocksFeSpec", "replicas"); err != nil {
		return fmt.Errorf("set fe replicas: %w", err)
	}
	if err := unstructured.SetNestedField(existing.Object, int64(replicas), "spec", "starRocksBeSpec", "replicas"); err != nil {
		return fmt.Errorf("set be replicas: %w", err)
	}

	if err := m.client.Patch(ctx, existing); err != nil {
		return fmt.Errorf("patch starrocks cluster: %w", err)
	}

	return nil
}

func (m *Manager) Uninstall(ctx context.Context) error {
	if err := m.ensureClient(); err != nil {
		return err
	}
	resources, err := m.loadResources()
	if err != nil {
		return fmt.Errorf("load resources: %w", err)
	}

	defs := m.GetResourceDefs()

	instanceDef := defs[len(defs)-1]
	operatorDefs := defs[1 : len(defs)-1]

	instanceResources := map[string][]*unstructured.Unstructured{
		instanceDef.Name: resources[instanceDef.Name],
	}
	if err := m.applyEng.DeleteResources(ctx, []plugin.ResourceDef{instanceDef}, instanceResources); err != nil {
		return fmt.Errorf("delete instance: %w", err)
	}

	opResources := make(map[string][]*unstructured.Unstructured)
	for _, d := range operatorDefs {
		opResources[d.Name] = resources[d.Name]
	}
	if err := m.applyEng.DeleteResources(ctx, operatorDefs, opResources); err != nil {
		return fmt.Errorf("delete operator: %w", err)
	}

	return nil
}

func (m *Manager) findStarRocksCluster(ctx context.Context) (*unstructured.Unstructured, error) {
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(schema.GroupVersionKind{
		Group:   "starrocks.com",
		Version: "v1",
		Kind:    "StarRocksCluster",
	})
	obj.SetName("starrocks-cluster")
	obj.SetNamespace(m.values.Namespace)

	return m.client.Get(ctx, obj)
}
