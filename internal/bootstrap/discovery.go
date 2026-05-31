package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"sigs.k8s.io/yaml"

	"polarisdata/pkg/resource"
)

type LocalDiscoveryResult struct {
	Discovered     bool                  `json:"discovered"`
	KubeConfigContent string              `json:"kubeconfig_content,omitempty"`
	Source         string                 `json:"source"`
	ClusterInfo    *resource.ConnectivityResult `json:"cluster_info,omitempty"`
	ClusterName    string                 `json:"cluster_name,omitempty"`
	Tools          []ToolInfo             `json:"tools"`
	Error          string                 `json:"error,omitempty"`
}

type ToolInfo struct {
	Name      string   `json:"name"`
	Installed bool     `json:"installed"`
	Version   string   `json:"version,omitempty"`
	Status    string   `json:"status,omitempty"`
	Clusters  []string `json:"clusters,omitempty"`
}

func defaultKubeconfigPath() string {
	if runtime.GOOS == "windows" {
		home := os.Getenv("USERPROFILE")
		if home == "" {
			home = filepath.Join(os.Getenv("HOMEDRIVE"), os.Getenv("HOMEPATH"))
		}
		return filepath.Join(home, ".kube", "config")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".kube", "config")
}

func LocalDiscovery(ctx context.Context) LocalDiscoveryResult {
	kubeconfigPath := defaultKubeconfigPath()
	result := LocalDiscoveryResult{
		Source: "none",
		Tools:  detectLocalTools(),
	}

	if kubeconfigPath == "" {
		result.Error = "cannot determine home directory"
		return result
	}

	data, err := os.ReadFile(kubeconfigPath)
	if err != nil {
		result.Error = "no local kubeconfig found"
		return result
	}

	result.Discovered = true
	result.KubeConfigContent = string(data)
	result.Source = "local"

	kc := &resource.Kubeconfig{}
	if err := yaml.Unmarshal([]byte(result.KubeConfigContent), kc); err != nil {
		result.Error = fmt.Sprintf("parse kubeconfig: %v", err)
		return result
	}
	result.ClusterName = kc.CurrentContext

	client, err := resource.NewK8sClientFromContent(result.KubeConfigContent)
	if err != nil {
		result.Error = fmt.Sprintf("build k8s client: %v", err)
		return result
	}

	connResult := resource.CheckConnectivity(ctx, client)
	result.ClusterInfo = &connResult

	return result
}

func detectLocalTools() []ToolInfo {
	tools := []ToolInfo{
		{Name: "kubectl"},
		{Name: "minikube"},
		{Name: "kind"},
	}

	for i, tool := range tools {
		path, err := findTool(tool.Name)
		if err != nil || path == "" {
			tools[i].Installed = false
			continue
		}
		tools[i].Installed = true
		tools[i].Version = getToolVersion(tool.Name, path)
	}

	if tools[1].Installed {
		tools[1].Status = getMinikubeStatus()
	}
	if tools[2].Installed {
		tools[2].Clusters = getKindClusters()
	}

	return tools
}

func findTool(name string) (string, error) {
	lookupCmd := "which"
	if runtime.GOOS == "windows" {
		lookupCmd = "where"
	}
	path, err := exec.LookPath(name)
	if err != nil {
		out, err2 := exec.Command(lookupCmd, name).Output()
		if err2 != nil {
			return "", err2
		}
		cleaned := strings.TrimSpace(string(out))
		if cleaned == "" || strings.Contains(cleaned, "not found") || strings.Contains(cleaned, "INFO") {
			return "", fmt.Errorf("not found")
		}
		return cleaned, nil
	}
	return path, nil
}

func getToolVersion(name, path string) string {
	out, err := exec.Command(path, "version", "--short").Output()
	if err != nil {
		out, err = exec.Command(path, "version").Output()
		if err != nil {
			return "unknown"
		}
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Version") || strings.Contains(line, "v") {
			parts := strings.Fields(line)
			for _, p := range parts {
				if strings.HasPrefix(p, "v") && len(p) > 1 {
					return p
				}
			}
		}
	}
	return "unknown"
}

func getMinikubeStatus() string {
	out, err := exec.Command("minikube", "status", "--output", "text").Output()
	if err != nil {
		return "stopped"
	}
	if strings.Contains(string(out), "Running") || strings.Contains(string(out), "running") {
		return "running"
	}
	return "stopped"
}

func getKindClusters() []string {
	out, err := exec.Command("kind", "get", "clusters").Output()
	if err != nil {
		return nil
	}
	clusters := []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		name := strings.TrimSpace(line)
		if name != "" && !strings.Contains(name, "No") {
			clusters = append(clusters, name)
		}
	}
	return clusters
}