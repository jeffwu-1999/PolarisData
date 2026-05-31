package deploy

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"polarisdata/pkg/db"
)

type AnsibleEngine struct {
	db *db.Database
}

func NewAnsibleEngine(database *db.Database) *AnsibleEngine {
	return &AnsibleEngine{db: database}
}

func (e *AnsibleEngine) CheckAnsibleAvailable() error {
	_, err := exec.LookPath("ansible-playbook")
	if err != nil {
		return fmt.Errorf("ansible-playbook command not found, please install Ansible")
	}
	return nil
}

func (e *AnsibleEngine) GenerateInventory(ctx context.Context, clusterID string) (string, error) {
	var nodes []db.Node
	if err := e.db.WithContext(ctx).Where("cluster_id = ?", clusterID).Find(&nodes).Error; err != nil {
		return "", fmt.Errorf("query nodes: %w", err)
	}
	if len(nodes) == 0 {
		return "", fmt.Errorf("no nodes found for cluster %s", clusterID)
	}

	groups := map[string][]string{}
	masterNodes := []string{}
	workerNodes := []string{}
	genericNodes := []string{}

	for _, n := range nodes {
		entry := fmt.Sprintf("%s ansible_host=%s ansible_user=%s ansible_ssh_port=%d",
			n.Hostname, n.IP, n.SSHUser, n.SSHPort)
		switch n.Role {
		case "master":
			masterNodes = append(masterNodes, entry)
		case "worker":
			workerNodes = append(workerNodes, entry)
		default:
			genericNodes = append(genericNodes, entry)
		}
	}

	if len(masterNodes) > 0 {
		groups["masters"] = masterNodes
	}
	if len(workerNodes) > 0 {
		groups["workers"] = workerNodes
	}
	if len(genericNodes) > 0 {
		groups["generic"] = genericNodes
	}

	var buf strings.Builder
	buf.WriteString("[all:children]\nmasters\nworkers\ngeneric\n\n")
	for groupName, entries := range groups {
		buf.WriteString(fmt.Sprintf("[%s]\n", groupName))
		for _, entry := range entries {
			buf.WriteString(entry + "\n")
		}
		buf.WriteString("\n")
	}
	buf.WriteString("[all:vars]\nansible_python_interpreter=/usr/bin/python3\n")

	tmpDir := os.TempDir()
	inventoryPath := filepath.Join(tmpDir, fmt.Sprintf("polaris-inventory-%s.ini", clusterID))
	if err := os.WriteFile(inventoryPath, []byte(buf.String()), 0600); err != nil {
		return "", fmt.Errorf("write inventory: %w", err)
	}

	return inventoryPath, nil
}

func (e *AnsibleEngine) CleanupInventory(inventoryPath string) {
	if inventoryPath != "" {
		os.Remove(inventoryPath)
	}
}

func (e *AnsibleEngine) getPlaybookPath(component string) (string, error) {
	_, filename, _, _ := runtime.Caller(0)
	baseDir := filepath.Join(filepath.Dir(filename), "..", "..", "deploy", "ansible", component)
	playbookPath := filepath.Join(baseDir, "deploy.yml")

	if _, err := os.Stat(playbookPath); err != nil {
		return "", fmt.Errorf("ansible playbook for %s not found at %s", component, playbookPath)
	}
	return playbookPath, nil
}

func (e *AnsibleEngine) DeployComponent(ctx context.Context, clusterID string, component string, inventoryPath string, task *db.DeployTask) error {
	playbookPath, err := e.getPlaybookPath(component)
	if err != nil {
		task.Status = "failed"
		task.ErrorMsg = err.Error()
		e.db.Save(task)
		return err
	}

	cmd := exec.CommandContext(ctx, "ansible-playbook", "-i", inventoryPath, playbookPath)
	output, err := cmd.CombinedOutput()

	task.LogOutput = string(output)

	if err != nil {
		task.Status = "failed"
		task.ErrorMsg = extractAnsibleError(string(output))
		e.db.Save(task)
		return fmt.Errorf("ansible-playbook %s failed: %w", component, err)
	}

	task.Status = "completed"
	task.Progress = 100
	task.CompletedAt = time.Now().Unix()
	e.db.Save(task)

	return nil
}

func extractAnsibleError(output string) string {
	lines := strings.Split(output, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.Contains(line, "fatal") || strings.Contains(line, "FAILED") || strings.Contains(line, "Error") {
			if len(line) > 200 {
				return line[:200]
			}
			return line
		}
	}
	return "ansible-playbook execution failed"
}

func (e *AnsibleEngine) Deploy(ctx context.Context, clusterID string, components []string) error {
	if err := e.CheckAnsibleAvailable(); err != nil {
		return err
	}

	inventoryPath, err := e.GenerateInventory(ctx, clusterID)
	if err != nil {
		return err
	}
	defer e.CleanupInventory(inventoryPath)

	depOrder := []string{}
	visited := map[string]bool{}
	deps := map[string][]string{
		"hdfs":      {},
		"spark":     {"hdfs"},
		"flink":     {"hdfs"},
		"starrocks": {},
	}

	for _, comp := range components {
		topologicalVisitAnsible(comp, deps, visited, &depOrder)
	}

	for _, compName := range depOrder {
		task := db.DeployTask{
			ClusterID:  clusterID,
			TaskType:   "deploy-ansible",
			Status:     "running",
			StartedAt:  time.Now().Unix(),
		}
		e.db.Create(&task)

		if err := e.DeployComponent(ctx, clusterID, compName, inventoryPath, &task); err != nil {
			return fmt.Errorf("ansible deploy %s: %w", compName, err)
		}
	}

	return e.InitializeCluster(ctx, clusterID, depOrder)
}

func topologicalVisitAnsible(comp string, deps map[string][]string, visited map[string]bool, order *[]string) {
	if visited[comp] {
		return
	}
	visited[comp] = true
	for _, dep := range deps[comp] {
		topologicalVisitAnsible(dep, deps, visited, order)
	}
	*order = append(*order, comp)
}

func (e *AnsibleEngine) InitializeCluster(ctx context.Context, clusterID string, deployedComponents []string) error {
	var cluster db.Cluster
	if err := e.db.WithContext(ctx).First(&cluster, "id = ?", clusterID).Error; err != nil {
		return fmt.Errorf("find cluster: %w", err)
	}

	cluster.Status = "ready"
	e.db.WithContext(ctx).Save(&cluster)
	return nil
}