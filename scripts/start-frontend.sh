module db

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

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
	ID          string `gorm:"primaryKey"`
	Name        string `gorm:"uniqueIndex;not null"`
	Description string
	Environment string `gorm:"not null;default:development"`
	DeployMode  string `gorm:"not null;default:ansible"`
	KubeConfig  string
	Status      string `gorm:"not null;default:creating"`
	CreatedAt   int64  `gorm:"autoCreateTime"`
	UpdatedAt   int64  `gorm:"autoUpdateTime"`
}

func (c *Cluster) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type Node struct {
	ID          string `gorm:"primaryKey"`
	ClusterID   string `gorm:"index;not null"`
	Hostname    string `gorm:"not null"`
	IP          string `gorm:"not null"`
	Role        string `gorm:"not null"`
	Status      string `gorm:"not null;default:pending"`
	SSHPort     int    `gorm:"default:22"`
	SSHUser     string `gorm:"default:root"`
	CPUCores    int
	MemoryMB    int
	DiskGB      int
	CreatedAt   int64  `gorm:"autoCreateTime"`
	UpdatedAt   int64  `gorm:"autoUpdateTime"`
}

func (n *Node) BeforeCreate(tx *gorm.DB) error {
	if n.ID == "" {
		n.ID = uuid.New().String()
	}
	return nil
}

type Component struct {
	ID          string `gorm:"primaryKey"`
	ClusterID   string `gorm:"index;not null"`
	Name        string `gorm:"not null"`
	Version     string `gorm:"not null"`
	Status      string `gorm:"not null;default:pending"`
	HealthState string `gorm:"not null;default:unknown"`
	NodeIDs     string
	CreatedAt   int64  `gorm:"autoCreateTime"`
	UpdatedAt   int64  `gorm:"autoUpdateTime"`
}

func (c *Component) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type ConfigVersion struct {
	ID           string `gorm:"primaryKey"`
	ComponentID  string `gorm:"index;not null"`
	ClusterID    string `gorm:"index;not null"`
	FileName     string `gorm:"not null"`
	Content      string `gorm:"type:text;not null"`
	VersionNum   int    `gorm:"not null"`
	Operator     string `gorm:"not null;default:system"`
	RolloutState string `gorm:"not null;default:pending"`
	CreatedAt    int64  `gorm:"autoCreateTime"`
}

func (c *ConfigVersion) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type AlertRule struct {
	ID          string `gorm:"primaryKey"`
	ClusterID   string `gorm:"index;not null"`
	ComponentID string `gorm:"index"`
	Name        string `gorm:"not null"`
	RuleType    string `gorm:"not null"`
	Condition   string `gorm:"not null"`
	Threshold   float64
	Duration    string
	Severity    string `gorm:"not null;default:warning"`
	Enabled     bool   `gorm:"not null;default:true"`
	Correlation string
	CreatedAt   int64  `gorm:"autoCreateTime"`
	UpdatedAt   int64  `gorm:"autoUpdateTime"`
}

func (a *AlertRule) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

type AlertHistory struct {
	ID          string `gorm:"primaryKey"`
	AlertRuleID string `gorm:"index;not null"`
	ClusterID   string `gorm:"index;not null"`
	ComponentID string `gorm:"index"`
	Severity    string `gorm:"not null"`
	Message     string `gorm:"not null"`
	Status      string `gorm:"not null;default:firing"`
	AckedBy     string
	Silenced    bool   `gorm:"not null;default:false"`
	FiredAt     int64  `gorm:"not null"`
	ResolvedAt  int64
}

func (a *AlertHistory) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

type AlertChannel struct {
	ID        string `gorm:"primaryKey"`
	ClusterID string `gorm:"index;not null"`
	Name      string `gorm:"not null"`
	Type      string `gorm:"not null"`
	Config    string `gorm:"type:text;not null"`
	Enabled   bool   `gorm:"not null;default:true"`
	CreatedAt int64  `gorm:"autoCreateTime"`
	UpdatedAt int64  `gorm:"autoUpdateTime"`
}

func (a *AlertChannel) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

type DeployTask struct {
	ID           string `gorm:"primaryKey"`
	ClusterID    string `gorm:"index;not null"`
	ComponentID  string `gorm:"index"`
	TaskType     string `gorm:"not null"`
	Status       string `gorm:"not null;default:pending"`
	Progress     int    `gorm:"not null;default:0"`
	LogOutput    string `gorm:"type:text"`
	ErrorMsg     string
	StartedAt    int64
	CompletedAt  int64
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
	ID        string `gorm:"primaryKey"`
	ClusterID string `gorm:"index;not null"`
	Component string `gorm:"index;not null"`
	Node      string `gorm:"not null"`
	Level     string `gorm:"not null"`
	Message   string `gorm:"type:text;not null"`
	Timestamp int64  `gorm:"index;not null"`
}

func (e *LogEntry) BeforeCreate(tx *gorm.DB) error {
	if e.ID == "" {
		e.ID = uuid.New().String()
	}
	return nil
}

type ResourceMetric struct {
	ID        string  `gorm:"primaryKey"`
	ClusterID string  `gorm:"index;not null"`
	NodeID    string  `gorm:"index"`
	Metric    string  `gorm:"not null"`
	Value     float64
	Timestamp int64  `gorm:"not null"
}

func (r *ResourceMetric) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

type ServiceProcess struct {
	ID         string `gorm:"primaryKey"`
	ClusterID  string `gorm:"index;not null"`
	Name       string `gorm:"not null"`
	Component  string `gorm:"not null"`
	Node       string `gorm:"not null"`
	Status     string `gorm:"not null;default:unknown"`
	PID        int    `gorm:"not null;default:0"`
	StartTime  int64  `gorm:"not null;default:0"`
	Uptime     int64  `gorm:"not null;default:0"`
	CreatedAt  int64  `gorm:"autoCreateTime"`
	UpdatedAt int64  `gorm:"autoUpdateTime"`
}

func (s *ServiceProcess) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.New().String()
	}
	return nil
}

type ComponentHealthOverview struct {
	ID            string `gorm:"primaryKey"`
	ClusterID     string `gorm:"index;not null"`
	Components   string `gorm:"type:text"`
	OverallStatus string `gorm:"not null;default:unknown"`
	Timestamp     int64  `gorm:"not null"`
	CreatedAt     int64  `gorm:"autoCreateTime"`
	UpdatedAt     int64  `gorm:"autoUpdateTime"`
}

func (c *ComponentHealthOverview) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}