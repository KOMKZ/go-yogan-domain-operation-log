package repository

import (
	"context"
	"time"

	"github.com/KOMKZ/go-yogan-domain-operation-log/model"
)

type ListFilters struct {
	OperatorID   *uint
	OperatorName string
	Module       string
	ResourceType string
	ResourceID   string
	Action       string
	Method       string
	Path         string
	ClientIP     string
	TraceID      string
	StartTime    *time.Time
	EndTime      *time.Time
	StatusCode   *int
	MinStatus    *int
	MaxStatus    *int
	Success      *bool
}

type StatsCount struct {
	Key   string
	Count int64
}

type FailureModuleStat struct {
	Key         string
	TotalCount  int64
	FailedCount int64
	FailureRate float64
}

type AnomalyWindowStat struct {
	Key         string
	TotalCount  int64
	FailedCount int64
	FailureRate float64
}

type StatsOptions struct {
	FailureRateThreshold float64
	MinSampleCount       int64
}

type OperationLogStats struct {
	ModuleStats        []StatsCount
	OperatorStats      []StatsCount
	DailyStats         []StatsCount
	FailureModuleStats []FailureModuleStat
	FailureStatusStats []StatsCount
	AnomalyWindows     []AnomalyWindowStat
}

type OperationLogRepository interface {
	Create(ctx context.Context, entry *model.OperationLog) error
	FindByID(ctx context.Context, id uint) (*model.OperationLog, error)
	Paginate(ctx context.Context, page, pageSize int, filters ListFilters) ([]model.OperationLog, int64, error)
	GetStats(ctx context.Context, filters ListFilters, limit int, opts StatsOptions) (*OperationLogStats, error)
	DeleteBefore(ctx context.Context, before time.Time) (int64, error)
}
