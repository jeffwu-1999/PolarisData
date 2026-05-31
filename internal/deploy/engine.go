package deploy

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"polarisdata/pkg/db"
	"polarisdata/pkg/plugin"
	"polarisdata/pkg/resource"
)

type DeployEngine struct {
	mu       sync.Mutex
	DB       *db.Database
	registry *plugin.Registry
	ansible  *AnsibleEngine
	Versions CompatibilityMatrix
}

type CompatibilityMatrix struct {
	Entries []VersionEntry
}

type VersionEntry struct {
	HDFS      string
	Spark     string
	Flink     string
	StarRocks string
}

func DefaultMatrix() CompatibilityMatrix {
	return CompatibilityMatrix{
		Entries: []VersionEntry{
			{HDFS: "3.3.6", Spark: "3.5.0", Flink: "1.18.0", StarRocks: "3.2.2"},
			{HDFS: "3.3.4", Spark: "3.4.1", Flink: "1.17.1", StarRocks: "3.1.5"},
			{HDFS: "3.3.2", Spark: "3.3.2", Flink: "1.16.1", StarRocks: "3.0.3"},
		},
	}
}

func NewDeployEngine(database *db.Database, registry *plugin.Registry) *DeployEngine {
	return &DeployEngine{
		DB:       database,
		registry: registry,
		ansible:  NewAnsibleEngine(database),
		Versions: DefaultMatrix(),
	}
}

func (e *DeployEngine) ValidateVersions(hdfsVer, sparkVer, flinkVer, starrocksVer string) error {
	for _, entry := range e.Versions.Entries {
		if matchVersion(entry.HDFS, hdfsVer) && matchVersion(entry.Spark, sparkVer) &&
			matchVersion(entry.Flink, flinkVer) && matchVersion(entry.StarRocks, starrocksVer) {
			return nil
		}
	}
	return fmt.Errorf("version combination not compatible: hdfs=%s spark=%s flink=%s starrocks=%s", hdfsVer, sparkVer, flinkVer, starrocksVer)
}

func (e *DeployEngine) GetDependencyOrder(components []string) []string {
	deps := map[string][]string{
		"hdfs":             {},
		"spark":            {"hdfs"},
		"flink":            {"hdfs"},
		"starrocks":        {},
		"polaris-platform": {"hdfs", "starrocks", "flink", "spark"},
	}
	order := []string{}
	visited := map[string]bool{}
	for _, comp := range components {
		e.topologicalVisit(comp, deps, visited, &order)
	}
	return order
}

func (e *DeployEngine) topologicalVisit(comp string, deps map[string][]string, visited map[string]bool, order *[]string) {
	if visited[comp] {
		return
	}
	visited[comp] = true
	for _, dep := range deps[comp] {
		e.topologicalVisit(dep, deps, visited, order)
	}
	*order = append(*order, comp)
}

func (e *DeployEngine) StartDeploy(clusterID string, components []string, kubeconfig string) (string, error) {
	ctx := context.Background()
	var cluster db.Cluster
	if err := e.DB.WithContext(ctx).First(&cluster, "id = ?", clusterID).Error; err != nil {
		return "", fmt.Errorf("find cluster: %w", err)
	}

	e.DB.Where("cluster_id = ?", clusterID).Delete(&db.DeployTask{})

	if cluster.DeployMode == "ansible" {
		taskID, err := e.startAnsibleDeploy(clusterID, components)
		if err != nil {
			return "", err
		}
		return taskID, nil
	}

	kubeconfigContent := cluster.KubeConfig
	if kubeconfigContent == "" {
		kubeconfigContent = kubeconfig
	}
	if kubeconfigContent == "" {
		task := db.DeployTask{
			ClusterID: clusterID,
			TaskType:  "deploy",
			Status:    "failed",
			ErrorMsg:  "no kubeconfig available for K8s deployment",
			StartedAt: time.Now().Unix(),
		}
		e.DB.Create(&task)
		return "", fmt.Errorf("no kubeconfig available for K8s deployment")
	}

	order := e.GetDependencyOrder(components)
	hasPlatform := false
	for _, c := range order {
		if c == "polaris-platform" {
			hasPlatform = true
			break
		}
	}
	if !hasPlatform {
		order = append(order, "polaris-platform")
	}

	parentTask := db.DeployTask{
		ClusterID:    clusterID,
		TaskType:     "deploy",
		Status:       "running",
		Progress:     0,
		StartedAt:    time.Now().Unix(),
	}
	e.DB.Create(&parentTask)

	componentTasks := make(map[string]string)
	for _, compName := range order {
		ct := db.DeployTask{
			ClusterID:    clusterID,
			ParentTaskID: parentTask.ID,
			TaskType:     compName,
			Status:       "pending",
			Progress:     0,
		}
		e.DB.Create(&ct)
		componentTasks[compName] = ct.ID
	}

	go e.runK8sDeploy(parentTask.ID, clusterID, kubeconfigContent, order, componentTasks)

	return parentTask.ID, nil
}

func (e *DeployEngine) startAnsibleDeploy(clusterID string, components []string) (string, error) {
	task := db.DeployTask{
		ClusterID: clusterID,
		TaskType:  "deploy",
		Status:    "running",
		Progress:  0,
		StartedAt: time.Now().Unix(),
	}
	e.DB.Create(&task)
	go func() {
		if err := e.ansible.Deploy(context.Background(), clusterID, components); err != nil {
			task.Status = "failed"
			task.ErrorMsg = err.Error()
			e.DB.Save(&task)
			return
		}
		task.Status = "completed"
		task.Progress = 100
		task.CompletedAt = time.Now().Unix()
		e.DB.Save(&task)
	}()
	return task.ID, nil
}

func (e *DeployEngine) runK8sDeploy(parentTaskID, clusterID, kubeconfigContent string, order []string, componentTasks map[string]string) {
	ctx := context.Background()

	client, err := resource.NewK8sClientFromContent(kubeconfigContent)
	if err != nil {
		e.updateParentTask(parentTaskID, "failed", 0, fmt.Sprintf("create k8s client: %v", err))
		e.failAllComponentTasks(componentTasks, err.Error())
		return
	}

	total := len(order)
	for i, compName := range order {
		compTaskID := componentTasks[compName]

		ct := db.DeployTask{}
		e.DB.First(&ct, "id = ?", compTaskID)
		ct.Status = "running"
		ct.StartedAt = time.Now().Unix()
		e.DB.Save(&ct)

		comp, ok := e.registry.Get(compName)
		if !ok {
			ct.Status = "failed"
			ct.ErrorMsg = fmt.Sprintf("component %s not registered", compName)
			e.DB.Save(&ct)
			e.updateParentTask(parentTaskID, "failed", i*100/total, ct.ErrorMsg)
			return
		}

		if setter, ok := comp.(plugin.ClientSetter); ok {
			setter.SetClient(client)
		}

		if err := comp.Install(ctx); err != nil {
			ct.Status = "failed"
			ct.ErrorMsg = err.Error()
			e.DB.Save(&ct)
			e.updateParentTask(parentTaskID, "failed", i*100/total, fmt.Sprintf("install %s: %v", compName, err))
			return
		}

		ct.Status = "completed"
		ct.Progress = 100
		ct.CompletedAt = time.Now().Unix()
		e.DB.Save(&ct)

		e.updateParentTask(parentTaskID, "running", (i+1)*100/total, "")
		log.Printf("deploy component %s completed for cluster %s", compName, clusterID)
	}

	if err := e.InitializeCluster(ctx, clusterID, order); err != nil {
		e.updateParentTask(parentTaskID, "failed", 90, fmt.Sprintf("cluster initialization: %v", err))
		return
	}

	e.updateParentTask(parentTaskID, "completed", 100, "")
}

func (e *DeployEngine) updateParentTask(taskID, status string, progress int, errorMsg string) {
	var task db.DeployTask
	e.DB.First(&task, "id = ?", taskID)
	task.Status = status
	task.Progress = progress
	if errorMsg != "" {
		task.ErrorMsg = errorMsg
	}
	if status == "completed" {
		task.CompletedAt = time.Now().Unix()
	}
	e.DB.Save(&task)
}

func (e *DeployEngine) failAllComponentTasks(componentTasks map[string]string, errorMsg string) {
	for _, taskID := range componentTasks {
		var ct db.DeployTask
		e.DB.First(&ct, "id = ?", taskID)
		ct.Status = "failed"
		ct.ErrorMsg = errorMsg
		e.DB.Save(&ct)
	}
}

func (e *DeployEngine) GetDeployStatus(clusterID string) ([]db.DeployTask, error) {
	var parent db.DeployTask
	e.DB.Where("cluster_id = ? AND task_type = ?", clusterID, "deploy").Order("started_at DESC").First(&parent)

	var tasks []db.DeployTask
	if parent.ID != "" {
		e.DB.Where("cluster_id = ? AND (id = ? OR parent_task_id = ?)", clusterID, parent.ID, parent.ID).Order("started_at ASC").Find(&tasks)
	}
	return tasks, nil
}

func (e *DeployEngine) InitializeCluster(ctx context.Context, clusterID string, deployedComponents []string) error {
	var cluster db.Cluster
	if err := e.DB.WithContext(ctx).First(&cluster, "id = ?", clusterID).Error; err != nil {
		return fmt.Errorf("find cluster: %w", err)
	}

	for _, compName := range deployedComponents {
		comp, ok := e.registry.Get(compName)
		if !ok {
			continue
		}
		status, err := comp.GetStatus(ctx)
		if err != nil {
			return fmt.Errorf("health check %s: %w", compName, err)
		}
		if status.Phase != "Running" {
			return fmt.Errorf("component %s not ready: phase=%s", compName, status.Phase)
		}
	}

	cluster.Status = "ready"
	e.DB.WithContext(ctx).Save(&cluster)
	return nil
}

func matchVersion(template, actual string) bool {
	if template == actual {
		return true
	}
	if template == "" || actual == "" {
		return true
	}
	return template == actual
}