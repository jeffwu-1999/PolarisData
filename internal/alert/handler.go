package alert

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
)

type AlertService struct {
	db *db.Database
}

func NewAlertService(database *db.Database) *AlertService {
	return &AlertService{db: database}
}

type CreateAlertRuleRequest struct {
	ClusterID    string                    `json:"cluster_id"`
	ComponentID  string                    `json:"component_id"`
	Name         string                    `json:"name"`
	RuleType     string                    `json:"rule_type"`
	Condition    string                    `json:"condition"`
	Threshold    float64                   `json:"threshold"`
	Duration     string                    `json:"duration"`
	Severity     string                    `json:"severity"`
	Correlation  []CorrelationCondition    `json:"correlation"`
	Enabled      bool                      `json:"enabled"`
}

type UpdateAlertRuleRequest struct {
	Condition string `json:"condition"`
	Threshold float64 `json:"threshold"`
	Duration  string `json:"duration"`
	Severity  string `json:"severity"`
	Enabled   bool   `json:"enabled"`
}

type CreateAlertChannelRequest struct {
	ClusterID string `json:"cluster_id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Config    string `json:"config"`
}

type CorrelationCondition struct {
	SourceComponent string `json:"source_component"`
	SourceCondition string `json:"source_condition"`
	TargetComponent string `json:"target_component"`
	Relationship    string `json:"relationship"`
}

func (s *AlertService) CreateAlertRule(ctx context.Context, req CreateAlertRuleRequest) (*db.AlertRule, error) {
	correlationJSON, err := json.Marshal(req.Correlation)
	if err != nil {
		return nil, fmt.Errorf("marshal correlation: %w", err)
	}

	rule := db.AlertRule{
		ClusterID:   req.ClusterID,
		ComponentID: req.ComponentID,
		Name:        req.Name,
		RuleType:    req.RuleType,
		Condition:   req.Condition,
		Threshold:   req.Threshold,
		Duration:    req.Duration,
		Severity:    req.Severity,
		Correlation: string(correlationJSON),
		Enabled:     req.Enabled,
	}

	if err := s.db.WithContext(ctx).Create(&rule).Error; err != nil {
		return nil, fmt.Errorf("create alert rule: %w", err)
	}

	return &rule, nil
}

func (s *AlertService) GetAlertRules(ctx context.Context, clusterID string, page int, pageSize int) (*api.PagedData, error) {
	var rules []db.AlertRule
	var total int64

	query := s.db.WithContext(ctx).Model(&db.AlertRule{}).Where("cluster_id = ?", clusterID)
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count alert rules: %w", err)
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("fetch alert rules: %w", err)
	}

	return &api.PagedData{
		Items: rules,
		Pagination: api.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	}, nil
}

func (s *AlertService) UpdateAlertRule(ctx context.Context, ruleID string, req UpdateAlertRuleRequest) (*db.AlertRule, error) {
	var rule db.AlertRule
	if err := s.db.WithContext(ctx).First(&rule, "id = ?", ruleID).Error; err != nil {
		return nil, fmt.Errorf("find alert rule: %w", err)
	}

	rule.Condition = req.Condition
	rule.Threshold = req.Threshold
	rule.Duration = req.Duration
	rule.Severity = req.Severity
	rule.Enabled = req.Enabled

	if err := s.db.WithContext(ctx).Save(&rule).Error; err != nil {
		return nil, fmt.Errorf("update alert rule: %w", err)
	}

	return &rule, nil
}

func (s *AlertService) DeleteAlertRule(ctx context.Context, ruleID string) error {
	if err := s.db.WithContext(ctx).Delete(&db.AlertRule{}, "id = ?", ruleID).Error; err != nil {
		return fmt.Errorf("delete alert rule: %w", err)
	}
	return nil
}

func (s *AlertService) GetAlertHistory(ctx context.Context, clusterID string, page int, pageSize int) (*api.PagedData, error) {
	var history []db.AlertHistory
	var total int64

	query := s.db.WithContext(ctx).Model(&db.AlertHistory{}).Where("cluster_id = ?", clusterID)
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count alert history: %w", err)
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("fired_at DESC").Find(&history).Error; err != nil {
		return nil, fmt.Errorf("fetch alert history: %w", err)
	}

	return &api.PagedData{
		Items: history,
		Pagination: api.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	}, nil
}

func (s *AlertService) AcknowledgeAlert(ctx context.Context, alertID string, ackedBy string) error {
	result := s.db.WithContext(ctx).Model(&db.AlertHistory{}).Where("id = ?", alertID).Updates(map[string]interface{}{
		"acked_by": ackedBy,
		"status":   "acknowledged",
	})
	if result.Error != nil {
		return fmt.Errorf("acknowledge alert: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("alert %s not found", alertID)
	}
	return nil
}

func (s *AlertService) SilenceAlert(ctx context.Context, alertID string, duration string) error {
	dur, err := time.ParseDuration(duration)
	if err != nil {
		return fmt.Errorf("invalid duration %s: %w", duration, err)
	}

	result := s.db.WithContext(ctx).Model(&db.AlertHistory{}).Where("id = ?", alertID).Updates(map[string]interface{}{
		"silenced":    true,
		"resolved_at": time.Now().Add(dur).Unix(),
	})
	if result.Error != nil {
		return fmt.Errorf("silence alert: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("alert %s not found", alertID)
	}

	return nil
}

func (s *AlertService) CreateAlertChannel(ctx context.Context, req CreateAlertChannelRequest) (*db.AlertChannel, error) {
	channel := db.AlertChannel{
		ClusterID: req.ClusterID,
		Name:      req.Name,
		Type:      req.Type,
		Config:    req.Config,
		Enabled:   true,
	}

	if err := s.db.WithContext(ctx).Create(&channel).Error; err != nil {
		return nil, fmt.Errorf("create alert channel: %w", err)
	}

	return &channel, nil
}

func (s *AlertService) GetAlertChannels(ctx context.Context, clusterID string) ([]db.AlertChannel, error) {
	var channels []db.AlertChannel
	if err := s.db.WithContext(ctx).Where("cluster_id = ?", clusterID).Find(&channels).Error; err != nil {
		return nil, fmt.Errorf("fetch alert channels: %w", err)
	}
	return channels, nil
}

func (s *AlertService) TestAlertChannel(ctx context.Context, channelID string) error {
	var channel db.AlertChannel
	if err := s.db.WithContext(ctx).First(&channel, "id = ?", channelID).Error; err != nil {
		return fmt.Errorf("find alert channel: %w", err)
	}

	switch channel.Type {
	case "webhook":
		return testWebhookChannel(channel.Config)
	case "email":
		return testEmailChannel(channel.Config)
	case "slack":
		return testSlackChannel(channel.Config)
	default:
		return fmt.Errorf("unsupported channel type: %s", channel.Type)
	}
}

func (s *AlertService) CorrelationAlertEngine(ctx context.Context, clusterID string) ([]db.AlertHistory, error) {
	var rules []db.AlertRule
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND enabled = ? AND correlation != ''", clusterID, true).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("fetch correlation rules: %w", err)
	}

	var triggered []db.AlertHistory

	for _, rule := range rules {
		var conditions []CorrelationCondition
		if err := json.Unmarshal([]byte(rule.Correlation), &conditions); err != nil {
			continue
		}

		if evaluateCorrelation(ctx, s.db, clusterID, conditions) {
			history := db.AlertHistory{
				AlertRuleID: rule.ID,
				ClusterID:   clusterID,
				ComponentID: rule.ComponentID,
				Severity:    rule.Severity,
				Message:     fmt.Sprintf("Correlation alert triggered for rule %s", rule.Name),
				Status:      "firing",
				FiredAt:     time.Now().Unix(),
			}
			if err := s.db.WithContext(ctx).Create(&history).Error; err != nil {
				continue
			}
			triggered = append(triggered, history)
		}
	}

	return triggered, nil
}

func evaluateCorrelation(ctx context.Context, database *db.Database, clusterID string, conditions []CorrelationCondition) bool {
	for _, cond := range conditions {
		var firingCount int64
		database.WithContext(ctx).Model(&db.AlertHistory{}).
			Where("cluster_id = ? AND component_id = ? AND status = ? AND message LIKE ?", clusterID, cond.SourceComponent, "firing", "%"+cond.SourceCondition+"%").
			Count(&firingCount)
		if firingCount == 0 {
			return false
		}
	}
	return true
}

func testWebhookChannel(config string) error {
	return fmt.Errorf("webhook channel test not yet implemented")
}

func testEmailChannel(config string) error {
	return fmt.Errorf("email channel test not yet implemented")
}

func testSlackChannel(config string) error {
	return fmt.Errorf("slack channel test not yet implemented")
}