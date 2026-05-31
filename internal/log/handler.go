package log

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
)

type LogSearchRequest struct {
	ClusterID string `json:"cluster_id"`
	Component string `json:"component"`
	Node      string `json:"node"`
	Keyword   string `json:"keyword"`
	StartTime int64  `json:"start_time"`
	EndTime   int64  `json:"end_time"`
	Page      int    `json:"page"`
	PageSize  int    `json:"page_size"`
}

type LogService struct {
	db *db.Database
}

func NewLogService(database *db.Database) *LogService {
	return &LogService{db: database}
}

func (s *LogService) SearchLogs(ctx context.Context, clusterID, componentName, nodeID, keyword string, startTime, endTime, page, pageSize int) (*api.PagedData, error) {
	query := s.db.WithContext(ctx).Model(&db.LogEntry{})

	if clusterID != "" {
		query = query.Where("cluster_id = ?", clusterID)
	}
	if componentName != "" {
		query = query.Where("component = ?", componentName)
	}
	if nodeID != "" {
		query = query.Where("node = ?", nodeID)
	}
	if keyword != "" {
		query = query.Where("message LIKE ?", "%"+keyword+"%")
	}
	if startTime > 0 {
		query = query.Where("timestamp >= ?", startTime)
	}
	if endTime > 0 {
		query = query.Where("timestamp <= ?", endTime)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var entries []db.LogEntry
	if err := query.Order("timestamp DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&entries).Error; err != nil {
		return nil, err
	}

	return &api.PagedData{
		Items: entries,
		Pagination: api.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	}, nil
}

func (s *LogService) GetLogEntry(ctx context.Context, entryID string) (*db.LogEntry, error) {
	var entry db.LogEntry
	if err := s.db.WithContext(ctx).Where("id = ?", entryID).First(&entry).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}

func (s *LogService) RegisterRoutes(r *chi.Mux) {
	r.Route("/api/v1/logs", func(r chi.Router) {
		r.Get("/", s.handleSearchLogs)
		r.Get("/{entryID}", s.handleGetLogEntry)
	})
}

func (s *LogService) handleSearchLogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pagination := api.ParsePagination(r)

	clusterID := r.URL.Query().Get("cluster_id")
	component := r.URL.Query().Get("component")
	node := r.URL.Query().Get("node")
	keyword := r.URL.Query().Get("keyword")
	startTime := queryInt(r, "start_time")
	endTime := queryInt(r, "end_time")

	result, err := s.SearchLogs(ctx, clusterID, component, node, keyword, startTime, endTime, pagination.Page, pagination.PageSize)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (s *LogService) handleGetLogEntry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	entryID := chi.URLParam(r, "entryID")

	entry, err := s.GetLogEntry(ctx, entryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			api.WriteJSON(w, http.StatusNotFound, api.Fail("log entry not found"))
			return
		}
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(entry))
}

func queryInt(r *http.Request, key string) int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return 0
	}
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}