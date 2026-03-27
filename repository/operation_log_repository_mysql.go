package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/KOMKZ/go-yogan-domain-operation-log/model"
	"gorm.io/gorm"
)

type OperationLogMySQLRepository struct {
	db *gorm.DB
}

func NewOperationLogMySQLRepository(db *gorm.DB) *OperationLogMySQLRepository {
	return &OperationLogMySQLRepository{db: db}
}

func (r *OperationLogMySQLRepository) Create(ctx context.Context, entry *model.OperationLog) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *OperationLogMySQLRepository) FindByID(ctx context.Context, id uint) (*model.OperationLog, error) {
	var item model.OperationLog
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *OperationLogMySQLRepository) Paginate(ctx context.Context, page, pageSize int, filters ListFilters) ([]model.OperationLog, int64, error) {
	var list []model.OperationLog
	var total int64

	query := buildFilteredQuery(r.db.WithContext(ctx), filters)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *OperationLogMySQLRepository) GetStats(ctx context.Context, filters ListFilters, limit int, opts StatsOptions) (*OperationLogStats, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	failureRateThreshold := opts.FailureRateThreshold
	if failureRateThreshold <= 0 {
		failureRateThreshold = 0.2
	}
	if failureRateThreshold > 1 {
		failureRateThreshold = 1
	}

	minSampleCount := opts.MinSampleCount
	if minSampleCount <= 0 {
		minSampleCount = 20
	}

	query := buildFilteredQuery(r.db.WithContext(ctx), filters)

	type pair struct {
		StatKey string `gorm:"column:stat_key"`
		Count   int64
	}
	type failureModulePair struct {
		StatKey string `gorm:"column:stat_key"`
		Total   int64  `gorm:"column:total"`
		Failed  int64  `gorm:"column:failed"`
	}
	type anomalyPair struct {
		StatKey string `gorm:"column:stat_key"`
		Total   int64  `gorm:"column:total"`
		Failed  int64  `gorm:"column:failed"`
	}

	dayExpr := "DATE_FORMAT(occurred_at, '%Y-%m-%d')"
	switch strings.ToLower(r.db.Dialector.Name()) {
	case "sqlite":
		dayExpr = "strftime('%Y-%m-%d', occurred_at)"
	case "postgres":
		dayExpr = "to_char(occurred_at, 'YYYY-MM-DD')"
	}

	var modules []pair
	if err := query.Session(&gorm.Session{}).
		Select("module as stat_key, COUNT(*) as count").
		Group("module").
		Order("count DESC").
		Limit(limit).
		Scan(&modules).Error; err != nil {
		return nil, err
	}

	var operators []pair
	if err := query.Session(&gorm.Session{}).
		Select("operator_name as stat_key, COUNT(*) as count").
		Group("operator_name").
		Order("count DESC").
		Limit(limit).
		Scan(&operators).Error; err != nil {
		return nil, err
	}

	var dailies []pair
	if err := query.Session(&gorm.Session{}).
		Select(dayExpr + " as stat_key, COUNT(*) as count").
		Group(dayExpr).
		Order("stat_key DESC").
		Limit(limit).
		Scan(&dailies).Error; err != nil {
		return nil, err
	}

	var failureModules []failureModulePair
	if err := query.Session(&gorm.Session{}).
		Select("module as stat_key, COUNT(*) as total, SUM(CASE WHEN success = 0 THEN 1 ELSE 0 END) as failed").
		Group("module").
		Having("SUM(CASE WHEN success = 0 THEN 1 ELSE 0 END) > 0").
		Order("failed DESC").
		Limit(limit).
		Scan(&failureModules).Error; err != nil {
		return nil, err
	}

	var failureStatuses []pair
	if err := query.Session(&gorm.Session{}).
		Where("success = ?", false).
		Select("CAST(status_code AS CHAR) as stat_key, COUNT(*) as count").
		Group("status_code").
		Order("count DESC").
		Limit(limit).
		Scan(&failureStatuses).Error; err != nil {
		return nil, err
	}

	hourExpr := "DATE_FORMAT(occurred_at, '%Y-%m-%d %H:00')"
	switch strings.ToLower(r.db.Dialector.Name()) {
	case "sqlite":
		hourExpr = "strftime('%Y-%m-%d %H:00', occurred_at)"
	case "postgres":
		hourExpr = "to_char(occurred_at, 'YYYY-MM-DD HH24:00')"
	}

	var anomalyPairs []anomalyPair
	if err := query.Session(&gorm.Session{}).
		Select(hourExpr + " as stat_key, COUNT(*) as total, SUM(CASE WHEN success = 0 THEN 1 ELSE 0 END) as failed").
		Group(hourExpr).
		Order("stat_key DESC").
		Limit(limit * 24).
		Scan(&anomalyPairs).Error; err != nil {
		return nil, err
	}

	stats := &OperationLogStats{
		ModuleStats:        make([]StatsCount, 0, len(modules)),
		OperatorStats:      make([]StatsCount, 0, len(operators)),
		DailyStats:         make([]StatsCount, 0, len(dailies)),
		FailureModuleStats: make([]FailureModuleStat, 0, len(failureModules)),
		FailureStatusStats: make([]StatsCount, 0, len(failureStatuses)),
		AnomalyWindows:     make([]AnomalyWindowStat, 0, len(anomalyPairs)),
	}
	for i := range modules {
		stats.ModuleStats = append(stats.ModuleStats, StatsCount{Key: modules[i].StatKey, Count: modules[i].Count})
	}
	for i := range operators {
		stats.OperatorStats = append(stats.OperatorStats, StatsCount{Key: operators[i].StatKey, Count: operators[i].Count})
	}
	for i := range dailies {
		stats.DailyStats = append(stats.DailyStats, StatsCount{Key: dailies[i].StatKey, Count: dailies[i].Count})
	}
	for i := range failureModules {
		item := failureModules[i]
		failureRate := 0.0
		if item.Total > 0 {
			failureRate = float64(item.Failed) / float64(item.Total)
		}
		stats.FailureModuleStats = append(stats.FailureModuleStats, FailureModuleStat{
			Key:         item.StatKey,
			TotalCount:  item.Total,
			FailedCount: item.Failed,
			FailureRate: failureRate,
		})
	}
	for i := range failureStatuses {
		stats.FailureStatusStats = append(stats.FailureStatusStats, StatsCount{Key: failureStatuses[i].StatKey, Count: failureStatuses[i].Count})
	}
	for i := range anomalyPairs {
		item := anomalyPairs[i]
		if item.Total < minSampleCount {
			continue
		}
		failureRate := 0.0
		if item.Total > 0 {
			failureRate = float64(item.Failed) / float64(item.Total)
		}
		if failureRate < failureRateThreshold {
			continue
		}
		stats.AnomalyWindows = append(stats.AnomalyWindows, AnomalyWindowStat{
			Key:         item.StatKey,
			TotalCount:  item.Total,
			FailedCount: item.Failed,
			FailureRate: failureRate,
		})
		if len(stats.AnomalyWindows) >= limit {
			break
		}
	}

	return stats, nil
}

func (r *OperationLogMySQLRepository) DeleteBefore(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).Where("occurred_at < ?", before).Delete(&model.OperationLog{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func buildFilteredQuery(db *gorm.DB, filters ListFilters) *gorm.DB {
	query := db.Model(&model.OperationLog{})

	if filters.OperatorID != nil {
		query = query.Where("operator_id = ?", *filters.OperatorID)
	}
	if name := strings.TrimSpace(filters.OperatorName); name != "" {
		query = query.Where("operator_name LIKE ?", "%"+name+"%")
	}
	if module := strings.TrimSpace(filters.Module); module != "" {
		query = query.Where("module = ?", module)
	}
	if resourceType := strings.TrimSpace(filters.ResourceType); resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}
	if resourceID := strings.TrimSpace(filters.ResourceID); resourceID != "" {
		query = query.Where("resource_id = ?", resourceID)
	}
	if action := strings.TrimSpace(filters.Action); action != "" {
		query = query.Where("action = ?", action)
	}
	if method := strings.TrimSpace(filters.Method); method != "" {
		query = query.Where("method = ?", strings.ToUpper(method))
	}
	if path := strings.TrimSpace(filters.Path); path != "" {
		query = query.Where("path LIKE ?", "%"+path+"%")
	}
	if clientIP := strings.TrimSpace(filters.ClientIP); clientIP != "" {
		query = query.Where("client_ip = ?", clientIP)
	}
	if traceID := strings.TrimSpace(filters.TraceID); traceID != "" {
		query = query.Where("trace_id = ?", traceID)
	}
	if filters.StartTime != nil {
		query = query.Where("occurred_at >= ?", *filters.StartTime)
	}
	if filters.EndTime != nil {
		query = query.Where("occurred_at <= ?", *filters.EndTime)
	}
	if filters.StatusCode != nil {
		query = query.Where("status_code = ?", *filters.StatusCode)
	}
	if filters.MinStatus != nil {
		query = query.Where("status_code >= ?", *filters.MinStatus)
	}
	if filters.MaxStatus != nil {
		query = query.Where("status_code <= ?", *filters.MaxStatus)
	}
	if filters.Success != nil {
		query = query.Where("success = ?", *filters.Success)
	}

	return query
}
