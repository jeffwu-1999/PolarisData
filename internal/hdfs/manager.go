package hdfs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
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
			return fmt.Errorf("create k8s client for hdfs: %w", err)
		}
	}
	m.client = client
	m.applyEng = resource.NewApplyEngine(client, false)
	return nil
}

func NewManager(kubeconfig string, values *resource.Values, opts ...Option) (*Manager, error) {
	v := values
	if v == nil {
		v = &resource.Values{Namespace: "polarisdata", Version: "3.3.6", Replicas: 3}
	} else if v.Version == "latest" {
		v2 := *v
		v2.Version = "3.3.6"
		v = &v2
	}
	m := &Manager{
		name:      "hdfs",
		values:    v,
		kubeconfig: kubeconfig,
	}

	for _, opt := range opts {
		opt(m)
	}

	if m.manifests == "" {
		_, filename, _, _ := runtime.Caller(0)
		m.manifests = filepath.Join(filepath.Dir(filename), "..", "..", "manifests", "hdfs")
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
		{Name: "namespace", FilePath: filepath.Join(m.manifests, "namespace.yaml"), DependsOn: nil},
		{Name: "config", FilePath: filepath.Join(m.manifests, "config.yaml"), DependsOn: []string{"namespace"}},
		{Name: "namenode", FilePath: filepath.Join(m.manifests, "namenode.yaml"), DependsOn: []string{"namespace", "config"}, ReadyCheck: &plugin.ReadyCheckConfig{}},
		{Name: "datanode", FilePath: filepath.Join(m.manifests, "datanode.yaml"), DependsOn: []string{"namenode"}, ReadyCheck: &plugin.ReadyCheckConfig{}},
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
	if err := m.ensureClient(); err != nil {
		return err
	}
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
			} else if isReady(live) {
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

	return &plugin.ComponentStatus{Name: m.Name(), Phase: phase, Resources: statuses}, nil
}

func isReady(obj *unstructured.Unstructured) bool {
	return resource.IsResourceReady(obj)
}

func (m *Manager) Scale(ctx context.Context, replicas int32) error {
	return fmt.Errorf("hdfs scale not yet implemented")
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
	reversed := make([]plugin.ResourceDef, len(defs))
	for i, d := range defs {
		reversed[len(defs)-1-i] = d
	}
	allResources := make(map[string][]*unstructured.Unstructured)
	for _, d := range reversed {
		allResources[d.Name] = resources[d.Name]
	}
	if err := m.applyEng.DeleteResources(ctx, reversed, allResources); err != nil {
		return fmt.Errorf("delete hdfs: %w", err)
	}

	return nil
}