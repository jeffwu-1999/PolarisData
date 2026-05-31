package db

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database struct {
	*gorm.DB
}

func New(dbPath string) (*Database, error) {
	if dbPath == "" {
		dbPath = "polarisdata.db"
	}
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", dbPath, err)
	}
	return &Database{db}, nil
}

func (d *Database) AutoMigrate() error {
	return d.DB.AutoMigrate(
		&Cluster{},
		&Node{},
		&Component{},
		&ConfigVersion{},
		&AlertRule{},
		&AlertHistory{},
		&AlertChannel{},
		&DeployTask{},
		&ComponentUI{},
		&LogEntry{},
		&ResourceMetric{},
		&ServiceProcess{},
		&ComponentHealthOverview{},
	)
}

type Cluster struct {
	ID          string `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"uniqueIndex;not null" json:"name"`
	Description string `json:"description"`
	Environment string `gorm:"not null;default:development" json:"environment"`
	DeployMode  string `gorm:"not null;default:ansible" json:"deploy_mode"`
	Source      string `gorm:"not null;default:remote" json:"source"`
	KubeConfig  string `json:"kube_config"`
	Status      string `gorm:"not null;default:creating" json:"status"`
	CreatedAt   int64  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   int64  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (c *Cluster) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type Node struct {
	ID          string `gorm:"primaryKey" json:"id"`
	ClusterID   string `gorm:"index;not null" json:"cluster_id"`
	Hostname    string `gorm:"not null" json:"hostname"`
	IP          string `gorm:"not null" json:"ip"`
	Role        string `gorm:"not null" json:"role"`
	Status      string `gorm:"not null;default:pending" json:"status"`
	SSHPort     int    `gorm:"default:22" json:"ssh_port"`
	SSHUser     string `gorm:"default:root" json:"ssh_user"`
	CPUCores    int    `json:"cpu_cores"`
	MemoryMB    int    `json:"memory_mb"`
	DiskGB      int    `json:"disk_gb"`
	CreatedAt   int64  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   int64  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (n *Node) BeforeCreate(tx *gorm.DB) error {
	if n.ID == "" {
		n.ID = uuid.New().String()
	}
	return nil
}

type Component struct {
	ID          string `gorm:"primaryKey" json:"id"`
	ClusterID   string `gorm:"index;not null" json:"cluster_id"`
	Name        string `gorm:"not null" json:"name"`
	Version     string `gorm:"not null" json:"version"`
	Status      string `gorm:"not null;default:pending" json:"status"`
	HealthState string `gorm:"not null;default:unknown" json:"health_state"`
	NodeIDs     string `json:"node_ids"`
	CreatedAt   int64  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   int64  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (c *Component) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type ConfigVersion struct {
	ID           string `gorm:"primaryKey" json:"id"`
	ComponentID  string `gorm:"index;not null" json:"component_id"`
	ClusterID    string `gorm:"index;not null" json:"cluster_id"`
	FileName     string `gorm:"not null" json:"file_name"`
	Content      string `gorm:"type:text;not null" json:"content"`
	VersionNum   int    `gorm:"not null" json:"version_num"`
	Operator     string `gorm:"not null;default:system" json:"operator"`
	RolloutState string `gorm:"not null;default:pending" json:"rollout_state"`
	CreatedAt    int64  `gorm:"autoCreateTime" json:"created_at"`
}

func (c *ConfigVersion) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type AlertRule struct {
	ID          string `gorm:"primaryKey" json:"id"`
	ClusterID   string `gorm:"index;not null" json:"cluster_id"`
	ComponentID string `gorm:"index" json:"component_id"`
	Name        string `gorm:"not null" json:"name"`
	RuleType    string `gorm:"not null" json:"rule_type"`
	Condition   string `gorm:"not null" json:"condition"`
	Threshold   float64 `json:"threshold"`
	Duration    string `json:"duration"`
	Severity    string `gorm:"not null;default:warning" json:"severity"`
	Enabled     bool   `gorm:"not null;default:true" json:"enabled"`
	Correlation string `json:"correlation"`
	CreatedAt   int64  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   int64  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (a *AlertRule) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

type AlertHistory struct {
	ID          string `gorm:"primaryKey" json:"id"`
	AlertRuleID string `gorm:"index;not null" json:"alert_rule_id"`
	ClusterID   string `gorm:"index;not null" json:"cluster_id"`
	ComponentID string `gorm:"index" json:"component_id"`
	Severity    string `gorm:"not null" json:"severity"`
	Message     string `gorm:"not null" json:"message"`
	Status      string `gorm:"not null;default:firing" json:"status"`
	AckedBy     string `json:"acked_by"`
	Silenced    bool   `gorm:"not null;default:false" json:"silenced"`
	FiredAt     int64  `gorm:"not null" json:"fired_at"`
	ResolvedAt  int64  `json:"resolved_at"`
}

func (a *AlertHistory) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

type AlertChannel struct {
	ID        string `gorm:"primaryKey" json:"id"`
	ClusterID string `gorm:"index;not null" json:"cluster_id"`
	Name      string `gorm:"not null" json:"name"`
	Type      string `gorm:"not null" json:"type"`
	Config    string `gorm:"type:text;not null" json:"config"`
	Enabled   bool   `gorm:"not null;default:true" json:"enabled"`
	CreatedAt int64  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt int64  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (a *AlertChannel) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

type DeployTask struct {
	ID           string `gorm:"primaryKey" json:"id"`
	ClusterID    string `gorm:"index;not null" json:"cluster_id"`
	ParentTaskID string `gorm:"index" json:"parent_task_id"`
	ComponentID  string `gorm:"index" json:"component_id"`
	TaskType     string `gorm:"not null" json:"task_type"`
	Status       string `gorm:"not null;default:pending" json:"status"`
	Progress     int    `gorm:"not null;default:0" json:"progress"`
	LogOutput    string `gorm:"type:text" json:"log_output"`
	ErrorMsg     string `json:"error_msg"`
	StartedAt    int64  `json:"started_at"`
	CompletedAt  int64  `json:"completed_at"`
}

func (d *DeployTask) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	return nil
}

type ComponentUI struct {
	ID            string `gorm:"primaryKey"`
	ClusterID     string `gorm:"index;not null"`
	ComponentName string `gorm:"not null" json:"component_name"`
	URL           string `gorm:"not null" json:"url"`
	Description   string `json:"description"`
	RegisteredAt  int64  `gorm:"autoCreateTime" json:"registered_at"`
}

func (c *ComponentUI) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type LogEntry struct {
	ID        string `gorm:"primaryKey" json:"id"`
	ClusterID string `gorm:"index;not null" json:"cluster_id"`
	Component string `gorm:"index;not null" json:"component"`
	Node      string `gorm:"not null" json:"node"`
	Level     string `gorm:"not null" json:"level"`
	Message   string `gorm:"type:text;not null" json:"message"`
	Timestamp int64  `gorm:"index;not null" json:"timestamp"`
}

func (e *LogEntry) BeforeCreate(tx *gorm.DB) error {
	if e.ID == "" {
		e.ID = uuid.New().String()
	}
	return nil
}

type ResourceMetric struct {
	ID        string  `gorm:"primaryKey" json:"id"`
	ClusterID string  `gorm:"index;not null" json:"cluster_id"`
	NodeID    string  `gorm:"index" json:"node_id"`
	Metric    string  `gorm:"not null" json:"metric"`
	Value     float64 `json:"value"`
	Timestamp int64   `gorm:"not null" json:"timestamp"`
}

func (r *ResourceMetric) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

type ServiceProcess struct {
	ID         string `gorm:"primaryKey" json:"id"`
	ClusterID  string `gorm:"index;not null" json:"cluster_id"`
	Name       string `gorm:"not null" json:"name"`
	Component  string `gorm:"not null" json:"component"`
	Node       string `gorm:"not null" json:"node"`
	Status     string `gorm:"not null;default:unknown" json:"status"`
	PID        int    `gorm:"not null;default:0" json:"pid"`
	StartTime  int64  `gorm:"not null;default:0" json:"start_time"`
	Uptime     int64  `gorm:"not null;default:0" json:"uptime"`
	CreatedAt  int64  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  int64  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (s *ServiceProcess) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.New().String()
	}
	return nil
}

type ComponentHealthOverview struct {
	ID            string `gorm:"primaryKey" json:"id"`
	ClusterID     string `gorm:"index;not null" json:"cluster_id"`
	Components    string `gorm:"type:text" json:"components"`
	OverallStatus string `gorm:"not null;default:unknown" json:"overall_status"`
	Timestamp     int64  `gorm:"not null" json:"timestamp"`
	CreatedAt     int64  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     int64  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (c *ComponentHealthOverview) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}