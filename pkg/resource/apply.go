package resource

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"polarisdata/pkg/plugin"
)

type ApplyEngine struct {
	client *K8sClient
	dryRun bool
}

func NewApplyEngine(client *K8sClient, dryRun bool) *ApplyEngine {
	return &ApplyEngine{
		client: client,
		dryRun: dryRun,
	}
}

func (e *ApplyEngine) Apply(ctx context.Context, defs []plugin.ResourceDef, resources map[string][]*unstructured.Unstructured) error {
	sorted, err := TopologicalSort(defs, resources)
	if err != nil {
		return fmt.Errorf("sort resources: %w", err)
	}

	for _, batch := range sorted {
		for _, obj := range batch {
			if err := e.applyOne(ctx, obj); err != nil {
				return err
			}
		}
	}

	return nil
}

func (e *ApplyEngine) applyOne(ctx context.Context, obj *unstructured.Unstructured) error {
	if e.dryRun {
		return nil
	}

	obj.SetResourceVersion("")
	if err := e.client.Patch(ctx, obj); err != nil {
		return fmt.Errorf("apply %s/%s: %w", obj.GetKind(), obj.GetName(), err)
	}

	return nil
}

func (e *ApplyEngine) DeleteResources(ctx context.Context, defs []plugin.ResourceDef, resources map[string][]*unstructured.Unstructured) error {
	sorted, err := TopologicalSort(defs, resources)
	if err != nil {
		return fmt.Errorf("sort resources: %w", err)
	}

	for i, j := 0, len(sorted)-1; i < j; i, j = i+1, j-1 {
		sorted[i], sorted[j] = sorted[j], sorted[i]
	}

	for _, batch := range sorted {
		for _, obj := range batch {
			if err := e.client.Delete(ctx, obj); err != nil {
				if !errors.IsNotFound(err) {
					return fmt.Errorf("delete %s/%s: %w", obj.GetKind(), obj.GetName(), err)
				}
			}
		}
	}

	return nil
}
