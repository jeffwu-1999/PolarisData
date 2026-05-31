package bootstrap

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"polarisdata/pkg/plugin"
	"polarisdata/pkg/resource"
)

type PlatformSelfDeploy struct {
	client    *resource.K8sClient
	values    *resource.Values
	applyEng  *resource.ApplyEngine
	manifests string
}

func (m *PlatformSelfDeploy) SetClient(client interface{}) {
	if c, ok := client.(*resource.K8sClient); ok {
		m.client = c
		m.applyEng = resource.NewApplyEngine(c, false)
	}
}

func NewPlatformSelfDeploy(client *resource.K8sClient, values *resource.Values) (*PlatformSelfDeploy, error) {
	m := &PlatformSelfDeploy{
		client: client,
		values: values,
	}

	_, filename, _, _ := runtime.Caller(0)
	m.manifests = filepath.Join(filepath.Dir(filename), "..", "..", "manifests", "polaris-platform-core")

	m.applyEng = resource.NewApplyEngine(client, false)
	return m, nil
}

func (m *PlatformSelfDeploy) Name() string {
	return "polaris-platform"
}

func (m *PlatformSelfDeploy) GetResourceDefs() []plugin.ResourceDef {
	return []plugin.ResourceDef{
		{
			Name:      "namespace",
			FilePath:  filepath.Join(m.manifests, "namespace.yaml"),
			DependsOn: nil,
		},
		{
			Name:      "pvc",
			FilePath:  filepath.Join(m.manifests, "pvc.yaml"),
			DependsOn: []string{"namespace"},
		},
		{
			Name:      "configmap",
			FilePath:  filepath.Join(m.manifests, "configmap.yaml"),
			DependsOn: []string{"namespace"},
		},
		{
			Name:      "service",
			FilePath:  filepath.Join(m.manifests, "service.yaml"),
			DependsOn: []string{"namespace"},
		},
		{
			Name:       "deployment",
			FilePath:   filepath.Join(m.manifests, "deployment.yaml"),
			DependsOn:  []string{"pvc", "configmap"},
			ReadyCheck: &plugin.ReadyCheckConfig{},
		},
	}
}

func (m *PlatformSelfDeploy) loadResources() (map[string][]*unstructured.Unstructured, error) {
	defs := m.GetResourceDefs()
	resources := make(map[string][]*unstructured.Unstructured)
	for _, def := range defs {
		objs, err := resource.LoadFile(def.FilePath, m.values)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", def.Name, err)
		}
		resources[def.Name] = objs
	}
	return resources, nil
}

func (m *PlatformSelfDeploy) Install(ctx context.Context) error {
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

func (m *PlatformSelfDeploy) Upgrade(ctx context.Context, opts plugin.UpgradeOptions) error {
	if opts.Version != "" {
		m.values.Version = opts.Version
	}
	return m.Install(ctx)
}

func (m *PlatformSelfDeploy) GetStatus(ctx context.Context) (*plugin.ComponentStatus, error) {
	resources, err := m.loadResources()
	if err != nil {
		return nil, fmt.Errorf("load resources: %w", err)
	}
	statuses := resource.CollectResourceStatuses(resources)
	phase := plugin.PhaseRunning
	for _, s := range statuses {
		if !s.Ready {
			phase = plugin.PhaseFailed
			break
		}
	}
	return &plugin.ComponentStatus{
		Name:      m.Name(),
		Phase:     phase,
		Resources: statuses,
	}, nil
}

func (m *PlatformSelfDeploy) Scale(ctx context.Context, replicas int32) error {
	return fmt.Errorf("polaris-platform does not support scaling")
}

func (m *PlatformSelfDeploy) Uninstall(ctx context.Context) error {
	resources, err := m.loadResources()
	if err != nil {
		return fmt.Errorf("load resources: %w", err)
	}
	defs := m.GetResourceDefs()
	opResources := make(map[string][]*unstructured.Unstructured)
	for _, d := range defs {
		opResources[d.Name] = resources[d.Name]
	}
	return m.applyEng.DeleteResources(ctx, defs, opResources)
}