package resource

import (
	"context"
	"time"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/wait"
	"polarisdata/pkg/plugin"
)

type HealthChecker struct {
	client *K8sClient
}

func NewHealthChecker(client *K8sClient) *HealthChecker {
	return &HealthChecker{client: client}
}

func (h *HealthChecker) WaitReady(ctx context.Context, obj *unstructured.Unstructured, cfg *plugin.ReadyCheckConfig) error {
	timeout := 5 * time.Minute
	interval := 5 * time.Second

	if cfg != nil {
		if cfg.Timeout > 0 {
			timeout = cfg.Timeout
		}
		if cfg.Interval > 0 {
			interval = cfg.Interval
		}
	}

	return wait.PollUntilContextTimeout(ctx, interval, timeout, true, func(ctx context.Context) (bool, error) {
		current, err := h.client.Get(ctx, obj)
		if err != nil {
			return false, nil
		}
		return IsResourceReady(current), nil
	})
}

func IsResourceReady(obj *unstructured.Unstructured) bool {
	kind := obj.GetKind()

	if kind == "Namespace" || kind == "Service" || kind == "ServiceAccount" ||
		kind == "ClusterRole" || kind == "ClusterRoleBinding" || kind == "Role" ||
		kind == "RoleBinding" || kind == "ConfigMap" || kind == "Secret" ||
		kind == "PersistentVolumeClaim" || kind == "CustomResourceDefinition" {
		return true
	}

	conditions, found, err := unstructured.NestedSlice(obj.Object, "status", "conditions")
	if err == nil && found {
		for _, c := range conditions {
			cond, ok := c.(map[string]interface{})
			if !ok {
				continue
			}
			if cond["type"] == "Ready" || cond["type"] == "Available" {
				if cond["status"] == "True" {
					return true
				}
			}
		}
	}

	phase, found, err := unstructured.NestedString(obj.Object, "status", "phase")
	if err == nil && found {
		return phase == "Running" || phase == "Active" || phase == "Succeeded"
	}

	replicas, found, err := unstructured.NestedInt64(obj.Object, "status", "readyReplicas")
	if err == nil && found && replicas > 0 {
		return true
	}

	return false
}

func CollectResourceStatuses(resources map[string][]*unstructured.Unstructured) []plugin.ResourceStatus {
	var statuses []plugin.ResourceStatus

	for name, objs := range resources {
		for _, obj := range objs {
			s := plugin.ResourceStatus{
				Name: name,
				Kind: obj.GetKind(),
			}
			if IsResourceReady(obj) {
				s.Ready = true
			} else {
				s.Reason = extractFailureReason(obj)
			}
			statuses = append(statuses, s)
		}
	}

	return statuses
}

func extractFailureReason(obj *unstructured.Unstructured) string {
	conditions, found, err := unstructured.NestedSlice(obj.Object, "status", "conditions")
	if err != nil || !found {
		return ""
	}

	for _, c := range conditions {
		cond, ok := c.(map[string]interface{})
		if !ok {
			continue
		}
		if cond["status"] == "False" {
			if msg, ok := cond["message"].(string); ok {
				return msg
			}
		}
	}

	return ""
}
