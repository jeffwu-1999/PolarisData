package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"polarisdata/pkg/db"
	"polarisdata/pkg/resource"
)

func autoCloneData(client *resource.K8sClient, namespace string, database *db.Database) error {
	dump := dumpLocalData(database)

	serviceURL := discoverInClusterServiceURL(client, namespace)
	if serviceURL == "" {
		return fmt.Errorf("could not discover in-cluster service URL")
	}

	seedURL := serviceURL + "/api/v1/bootstrap/seed"

	backoffs := []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}

	for i, backoff := range backoffs {
		if i > 0 {
			log.Printf("data clone retry %d, waiting %v", i+1, backoff)
			time.Sleep(backoff)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		payload, _ := json.Marshal(dump)
		body, status, err := client.RawPost(ctx, seedURL, payload)
		cancel()

		if err != nil {
			log.Printf("data clone attempt %d failed: %v", i+1, err)
			continue
		}

		if status != 200 && status != 201 {
			log.Printf("data clone attempt %d returned status %d: %s", i+1, status, string(body))
			continue
		}

		log.Printf("data clone succeeded on attempt %d", i+1)
		return nil
	}

	return fmt.Errorf("data clone failed after 5 retries")
}

func dumpLocalData(database *db.Database) map[string]interface{} {
	var clusters []db.Cluster
	var nodes []db.Node
	var components []db.Component
	var deployTasks []db.DeployTask
	var configVersions []db.ConfigVersion
	var alertRules []db.AlertRule
	var alertHistory []db.AlertHistory
	var alertChannels []db.AlertChannel
	var componentUIs []db.ComponentUI
	var logEntries []db.LogEntry
	var resourceMetrics []db.ResourceMetric
	var serviceProcesses []db.ServiceProcess

	database.Find(&clusters)
	database.Find(&nodes)
	database.Find(&components)
	database.Find(&deployTasks)
	database.Find(&configVersions)
	database.Find(&alertRules)
	database.Find(&alertHistory)
	database.Find(&alertChannels)
	database.Find(&componentUIs)
	database.Find(&logEntries)
	database.Find(&resourceMetrics)
	database.Find(&serviceProcesses)

	return map[string]interface{}{
		"clusters":          clusters,
		"nodes":             nodes,
		"components":        components,
		"deploy_tasks":      deployTasks,
		"config_versions":   configVersions,
		"alert_rules":       alertRules,
		"alert_history":     alertHistory,
		"alert_channels":    alertChannels,
		"component_uis":     componentUIs,
		"log_entries":       logEntries,
		"resource_metrics":  resourceMetrics,
		"service_processes": serviceProcesses,
	}
}

func discoverInClusterServiceURL(client *resource.K8sClient, namespace string) string {
	url := client.APIHost() + "/api/v1/namespaces/" + namespace + "/services"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	body, status, err := client.RawGet(ctx, url)
	cancel()

	if err != nil || status != 200 {
		return ""
	}

	var svcList struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Spec struct {
				ClusterIP string `json:"clusterIP"`
				Ports     []struct {
					Port int `json:"port"`
				} `json:"ports"`
			} `json:"spec"`
		} `json:"items"`
	}

	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&svcList); err != nil {
		return ""
	}

	for _, svc := range svcList.Items {
		if svc.Metadata.Name == "polaris-platform-core" {
			if len(svc.Spec.Ports) > 0 && svc.Spec.ClusterIP != "" && svc.Spec.ClusterIP != "None" {
				return fmt.Sprintf("http://%s:%d", svc.Spec.ClusterIP, svc.Spec.Ports[0].Port)
			}
		}
	}

	return ""
}