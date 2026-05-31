package config

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
)

type ConfigService struct {
	db *db.Database
}

func NewConfigService(database *db.Database) *ConfigService {
	return &ConfigService{db: database}
}

func (s *ConfigService) RegisterRoutes(r *chi.Mux) {
	r.Route("/api/v1/config", func(sub chi.Router) {
		sub.Get("/{clusterID}/{componentName}/{fileName}", s.handleGetConfig)
		sub.Post("/{clusterID}/{componentName}/{fileName}", s.handleModifyConfig)
		sub.Get("/{clusterID}/{componentName}/{fileName}/versions", s.handleGetVersionHistory)
		sub.Get("/{clusterID}/{componentName}/{fileName}/compare", s.handleCompareVersions)
		sub.Post("/{clusterID}/{componentName}/{fileName}/rollback/{versionNum}", s.handleRollback)
		sub.Post("/{clusterID}/{configVersionID}/rollout", s.handleRolloutConfig)
	})
}

func (s *ConfigService) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	fileName := chi.URLParam(r, "fileName")
	nodeID := r.URL.Query().Get("node_id")

	content, err := s.GetConfig(r.Context(), clusterID, componentName, nodeID, fileName)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(content))
}

func (s *ConfigService) handleModifyConfig(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	fileName := chi.URLParam(r, "fileName")

	var req ModifyConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	req.ClusterID = clusterID
	req.ComponentName = componentName
	req.FileName = fileName

	if req.Operator == "" {
		req.Operator = "system"
	}

	version, err := s.ModifyConfig(r.Context(), req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(version))
}

func (s *ConfigService) handleGetVersionHistory(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	fileName := chi.URLParam(r, "fileName")

	pagination := api.ParsePagination(r)

	result, err := s.GetVersionHistory(r.Context(), clusterID, componentName, fileName, pagination.Page, pagination.PageSize)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (s *ConfigService) handleCompareVersions(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	fileName := chi.URLParam(r, "fileName")
	v1 := r.URL.Query().Get("v1")
	v2 := r.URL.Query().Get("v2")

	diff, err := s.CompareVersions(r.Context(), clusterID, componentName, fileName, v1, v2)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(diff))
}

func (s *ConfigService) handleRollback(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	fileName := chi.URLParam(r, "fileName")
	versionNum := chi.URLParam(r, "versionNum")

	err := s.Rollback(r.Context(), clusterID, componentName, fileName, versionNum)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(nil))
}

func (s *ConfigService) handleRolloutConfig(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	configVersionID := chi.URLParam(r, "configVersionID")

	var body struct {
		TargetNodes []string `json:"target_nodes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	err := s.RolloutConfig(r.Context(), clusterID, configVersionID, body.TargetNodes)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(nil))
}

type ModifyConfigRequest struct {
	ClusterID     string `json:"cluster_id"`
	ComponentName string `json:"component_name"`
	NodeID        string `json:"node_id"`
	FileName      string `json:"file_name"`
	Content       string `json:"content"`
	Operator      string `json:"operator"`
}

type ConfigDiff struct {
	OldContent    string   `json:"old_content"`
	NewContent    string   `json:"new_content"`
	ChangedFields []string `json:"changed_fields"`
}

func (s *ConfigService) GetConfig(ctx context.Context, clusterID, componentName, nodeID, fileName string) (string, error) {
	var component db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND name = ?", clusterID, componentName).First(&component).Error; err != nil {
		return "", fmt.Errorf("find component %s/%s: %w", clusterID, componentName, err)
	}

	var version db.ConfigVersion
	query := s.db.WithContext(ctx).Where("component_id = ? AND cluster_id = ? AND file_name = ?", component.ID, clusterID, fileName)
	if err := query.Order("version_num DESC").First(&version).Error; err != nil {
		return "", fmt.Errorf("find config version for %s/%s/%s: %w", clusterID, componentName, fileName, err)
	}

	return version.Content, nil
}

func (s *ConfigService) ModifyConfig(ctx context.Context, req ModifyConfigRequest) (*db.ConfigVersion, error) {
	if err := validateConfigContent(req.FileName, req.Content); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	var component db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND name = ?", req.ClusterID, req.ComponentName).First(&component).Error; err != nil {
		return nil, fmt.Errorf("find component %s/%s: %w", req.ClusterID, req.ComponentName, err)
	}

	var maxVersion db.ConfigVersion
	s.db.WithContext(ctx).Where("component_id = ? AND cluster_id = ? AND file_name = ?", component.ID, req.ClusterID, req.FileName).
		Order("version_num DESC").First(&maxVersion)

	nextVersionNum := 1
	if maxVersion.ID != "" {
		nextVersionNum = maxVersion.VersionNum + 1
	}

	newVersion := db.ConfigVersion{
		ComponentID:  component.ID,
		ClusterID:    req.ClusterID,
		FileName:     req.FileName,
		Content:      req.Content,
		VersionNum:   nextVersionNum,
		Operator:     req.Operator,
		RolloutState: "pending",
	}

	if err := s.db.WithContext(ctx).Create(&newVersion).Error; err != nil {
		return nil, fmt.Errorf("create config version: %w", err)
	}

	return &newVersion, nil
}

func (s *ConfigService) GetVersionHistory(ctx context.Context, clusterID, componentName, fileName string, page, pageSize int) (*api.PagedData, error) {
	var component db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND name = ?", clusterID, componentName).First(&component).Error; err != nil {
		return nil, fmt.Errorf("find component %s/%s: %w", clusterID, componentName, err)
	}

	var total int64
	s.db.WithContext(ctx).Model(&db.ConfigVersion{}).
		Where("component_id = ? AND cluster_id = ? AND file_name = ?", component.ID, clusterID, fileName).
		Count(&total)

	var versions []db.ConfigVersion
	offset := (page - 1) * pageSize
	if err := s.db.WithContext(ctx).
		Where("component_id = ? AND cluster_id = ? AND file_name = ?", component.ID, clusterID, fileName).
		Order("version_num DESC").
		Offset(offset).Limit(pageSize).
		Find(&versions).Error; err != nil {
		return nil, fmt.Errorf("list config versions: %w", err)
	}

	return &api.PagedData{
		Items: versions,
		Pagination: api.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	}, nil
}

func (s *ConfigService) CompareVersions(ctx context.Context, clusterID, componentName, fileName, v1, v2 string) (*ConfigDiff, error) {
	var component db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND name = ?", clusterID, componentName).First(&component).Error; err != nil {
		return nil, fmt.Errorf("find component %s/%s: %w", clusterID, componentName, err)
	}

	var oldVer, newVer db.ConfigVersion
	if err := s.db.WithContext(ctx).Where("component_id = ? AND cluster_id = ? AND file_name = ? AND version_num = ?", component.ID, clusterID, fileName, v1).First(&oldVer).Error; err != nil {
		return nil, fmt.Errorf("find version %s: %w", v1, err)
	}
	if err := s.db.WithContext(ctx).Where("component_id = ? AND cluster_id = ? AND file_name = ? AND version_num = ?", component.ID, clusterID, fileName, v2).First(&newVer).Error; err != nil {
		return nil, fmt.Errorf("find version %s: %w", v2, err)
	}

	changedFields := diffFields(oldVer.Content, newVer.Content)

	return &ConfigDiff{
		OldContent:    oldVer.Content,
		NewContent:    newVer.Content,
		ChangedFields: changedFields,
	}, nil
}

func (s *ConfigService) Rollback(ctx context.Context, clusterID, componentName, fileName, versionNum string) error {
	var component db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND name = ?", clusterID, componentName).First(&component).Error; err != nil {
		return fmt.Errorf("find component %s/%s: %w", clusterID, componentName, err)
	}

	var target db.ConfigVersion
	if err := s.db.WithContext(ctx).
		Where("component_id = ? AND cluster_id = ? AND file_name = ? AND version_num = ?", component.ID, clusterID, fileName, versionNum).
		First(&target).Error; err != nil {
		return fmt.Errorf("find version %s: %w", versionNum, err)
	}

	var maxVersion db.ConfigVersion
	s.db.WithContext(ctx).Where("component_id = ? AND cluster_id = ? AND file_name = ?", component.ID, clusterID, fileName).
		Order("version_num DESC").First(&maxVersion)

	rollbackVersion := db.ConfigVersion{
		ComponentID:  component.ID,
		ClusterID:    clusterID,
		FileName:     fileName,
		Content:      target.Content,
		VersionNum:   maxVersion.VersionNum + 1,
		Operator:     "rollback",
		RolloutState: "pending",
	}

	if err := s.db.WithContext(ctx).Create(&rollbackVersion).Error; err != nil {
		return fmt.Errorf("create rollback version: %w", err)
	}

	return nil
}

func (s *ConfigService) RolloutConfig(ctx context.Context, clusterID string, configVersionID string, targetNodes []string) error {
	var version db.ConfigVersion
	if err := s.db.WithContext(ctx).Where("id = ? AND cluster_id = ?", configVersionID, clusterID).First(&version).Error; err != nil {
		return fmt.Errorf("find config version %s: %w", configVersionID, err)
	}

	rolloutTask := db.DeployTask{
		ClusterID:   clusterID,
		ComponentID: version.ComponentID,
		TaskType:    "config_rollout",
		Status:      "running",
		StartedAt:   0,
	}
	if err := s.db.WithContext(ctx).Create(&rolloutTask).Error; err != nil {
		return fmt.Errorf("create rollout task: %w", err)
	}

	version.RolloutState = "rolling_out"
	if err := s.db.WithContext(ctx).Save(&version).Error; err != nil {
		return fmt.Errorf("update rollout state: %w", err)
	}

	rolloutTask.Status = "completed"
	rolloutTask.Progress = 100
	s.db.WithContext(ctx).Save(&rolloutTask)

	version.RolloutState = "rolled_out"
	s.db.WithContext(ctx).Save(&version)

	return nil
}

func validateConfigContent(fileName, content string) error {
	ext := strings.ToLower(fileName)
	for _, suffix := range []string{".xml", ".yaml", ".yml", ".properties"} {
		if strings.HasSuffix(ext, suffix) {
			ext = suffix
			break
		}
	}

	switch ext {
	case ".xml":
		return ValidateXML(content)
	case ".yaml", ".yml":
		return ValidateYAML(content)
	case ".properties":
		return ValidateProperties(content)
	default:
		return nil
	}
}

func ValidateXML(content string) error {
	if content == "" {
		return fmt.Errorf("empty XML content")
	}

	openCount := strings.Count(content, "<")
	closeCount := strings.Count(content, ">")
	if openCount != closeCount {
		return fmt.Errorf("mismatched XML tags: %d opening, %d closing brackets", openCount, closeCount)
	}

	if strings.Contains(content, "<") && !strings.Contains(content, "</") && !strings.Contains(content, "/>") {
		return fmt.Errorf("XML content has opening tags but no closing tags")
	}

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "<") && !strings.HasPrefix(trimmed, "<!") && !strings.HasPrefix(trimmed, "<?") {
			if strings.Contains(trimmed, "</") || strings.Contains(trimmed, "/>") {
				continue
			}
			tagEnd := strings.Index(trimmed, ">")
			if tagEnd == -1 {
				return fmt.Errorf("unclosed tag on line: %s", trimmed)
			}
		}
	}

	return nil
}

func ValidateYAML(content string) error {
	if content == "" {
		return fmt.Errorf("empty YAML content")
	}

	lines := strings.Split(content, "\n")
	for i, line := range lines {
		tabIdx := strings.Index(line, "\t")
		if tabIdx != -1 {
			return fmt.Errorf("YAML contains tab character at line %d (YAML does not allow tabs for indentation)", i+1)
		}
	}

	return nil
}

func ValidateProperties(content string) error {
	if content == "" {
		return fmt.Errorf("empty properties content")
	}

	lines := strings.Split(content, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "!") {
			continue
		}

		if !strings.Contains(trimmed, "=") && !strings.Contains(trimmed, ":") {
			return fmt.Errorf("invalid property format at line %d: missing separator (= or :)", i+1)
		}

		sepIdx := strings.IndexAny(trimmed, "=:")
		key := strings.TrimSpace(trimmed[:sepIdx])
		if key == "" {
			return fmt.Errorf("empty property key at line %d", i+1)
		}
	}

	return nil
}

func diffFields(oldContent, newContent string) []string {
	oldLines := strings.Split(oldContent, "\n")
	newLines := strings.Split(newContent, "\n")

	oldMap := parseKeyValueLines(oldLines)
	newMap := parseKeyValueLines(newLines)

	changed := []string{}
	for key, newVal := range newMap {
		if oldVal, exists := oldMap[key]; !exists || oldVal != newVal {
			changed = append(changed, key)
		}
	}
	for key := range oldMap {
		if _, exists := newMap[key]; !exists {
			changed = append(changed, key)
		}
	}

	return changed
}

func parseKeyValueLines(lines []string) map[string]string {
	result := map[string]string{}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "!") || strings.HasPrefix(trimmed, "<") {
			continue
		}
		if idx := strings.IndexAny(trimmed, "=:"); idx != -1 {
			key := strings.TrimSpace(trimmed[:idx])
			val := strings.TrimSpace(trimmed[idx+1:])
			result[key] = val
		}
	}
	return result
}