package plugin

import (
	"context"
	"time"
)

type Phase string

const (
	PhaseInstalling Phase = "Installing"
	PhaseRunning    Phase = "Running"
	PhaseFailed     Phase = "Failed"
	PhaseUnknown    Phase = "Unknown"
)

type ComponentStatus struct {
	Name      string              `json:"name"`
	Phase     Phase               `json:"phase"`
	Resources []ResourceStatus    `json:"resources,omitempty"`
	Message   string              `json:"message,omitempty"`
}

type ResourceStatus struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Ready  bool   `json:"ready"`
	Reason string `json:"reason,omitempty"`
}

type UpgradeOptions struct {
	Version string
	Values  map[string]interface{}
}

type ReadyCheckConfig struct {
	Timeout  time.Duration
	Interval time.Duration
}

type ResourceDef struct {
	Name       string
	FilePath   string
	DependsOn  []string
	ReadyCheck *ReadyCheckConfig
}

type Option func(interface{})

type ManifestSetter interface {
	SetManifests(string)
}

type ClientSetter interface {
	SetClient(client interface{})
}

func WithManifestsDir(dir string) Option {
	return func(m interface{}) {
		if s, ok := m.(ManifestSetter); ok {
			s.SetManifests(dir)
		}
	}
}

type Component interface {
	Name() string
	GetResourceDefs() []ResourceDef
	Install(ctx context.Context) error
	Upgrade(ctx context.Context, opts UpgradeOptions) error
	GetStatus(ctx context.Context) (*ComponentStatus, error)
	Scale(ctx context.Context, replicas int32) error
	Uninstall(ctx context.Context) error
}
