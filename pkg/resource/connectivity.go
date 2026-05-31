package resource

import (
	"context"
	"encoding/json"
	"fmt"
)

type ConnectivityResult struct {
	Connected   bool   `json:"connected"`
	Permissions string `json:"permissions"`
	NodeCount   int    `json:"node_count"`
	Error       string `json:"error,omitempty"`
}

func CheckConnectivity(ctx context.Context, client *K8sClient) ConnectivityResult {
	result := ConnectivityResult{}

	body, status, err := client.RawGet(ctx, client.APIHost()+"/api/v1/nodes")
	if err != nil {
		result.Error = fmt.Sprintf("connection failed: %v", err)
		return result
	}
	if status != 200 {
		result.Error = fmt.Sprintf("api returned status %d", status)
		return result
	}

	result.Connected = true

	var nodesResp struct {
		Items []struct{} `json:"items"`
	}
	if json.Unmarshal(body, &nodesResp) == nil {
		result.NodeCount = len(nodesResp.Items)
	}

	result.Permissions = checkPermissions(ctx, client)

	if result.Permissions != "cluster-admin" {
		result.Error = fmt.Sprintf("insufficient permissions: %s, cluster-admin required", result.Permissions)
	}

	return result
}

func checkPermissions(ctx context.Context, client *K8sClient) string {
	sar := map[string]interface{}{
		"apiVersion": "authorization.k8s.io/v1",
		"kind":       "SelfSubjectAccessReview",
		"spec": map[string]interface{}{
			"resourceAttributes": map[string]interface{}{
				"namespace": "",
				"verb":      "*",
				"group":     "*",
				"resource":  "*",
			},
		},
	}

	payload, err := json.Marshal(sar)
	if err != nil {
		return "unknown"
	}

	body, status, err := client.RawPost(ctx, client.APIHost()+"/apis/authorization.k8s.io/v1/selfsubjectaccessreviews", payload)
	if err != nil || status != 201 && status != 200 {
		return "unknown"
	}

	var reviewResp struct {
		Status struct {
			Allowed bool `json:"allowed"`
		} `json:"status"`
	}
	if json.Unmarshal(body, &reviewResp) != nil {
		return "unknown"
	}

	if reviewResp.Status.Allowed {
		return "cluster-admin"
	}
	return "read-only"
}