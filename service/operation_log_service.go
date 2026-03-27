package service

import (
	"context"
	"strings"
	"time"

	domainerrors "github.com/KOMKZ/go-yogan-domain-operation-log/errors"
	"github.com/KOMKZ/go-yogan-domain-operation-log/model"
	"github.com/KOMKZ/go-yogan-domain-operation-log/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"go.uber.org/zap"
)

const maxRequestSummaryLength = 2048

type OperationLogService struct {
	repo   repository.OperationLogRepository
	logger *logger.CtxZapLogger
}

type CreateInput struct {
	OperatorID     uint
	OperatorName   string
	Module         string
	ResourceType   string
	ResourceID     string
	ResourceName   string
	Action         string
	Method         string
	Path           string
	ClientIP       string
	UserAgent      string
	RequestSummary string
	BeforeSnapshot string
	AfterSnapshot  string
	ChangeDiff     string
	ResultSummary  string
	StatusCode     int
	Success        bool
	TraceID        string
	Signature      string
	OccurredAt     *time.Time
}

type ListInput struct {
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

type StatsInput struct {
	Module               string
	StartTime            *time.Time
	EndTime              *time.Time
	Limit                int
	FailureRateThreshold float64
	MinSampleCount       int64
}

func NewOperationLogService(repo repository.OperationLogRepository, log *logger.CtxZapLogger) *OperationLogService {
	return &OperationLogService{repo: repo, logger: log}
}

func (s *OperationLogService) Create(ctx context.Context, input CreateInput) (*model.OperationLog, error) {
	if input.OperatorID == 0 {
		return nil, domainerrors.ErrOperationLogInvalidInput.WithMsg("operator_id 不能为空")
	}

	module := strings.TrimSpace(input.Module)
	if module == "" {
		module = "unknown"
	}
	action := strings.TrimSpace(input.Action)
	if action == "" {
		action = "unknown"
	}
	method := strings.ToUpper(strings.TrimSpace(input.Method))
	if method == "" {
		method = "UNKNOWN"
	}
	path := strings.TrimSpace(input.Path)
	if path == "" {
		path = "/"
	}

	requestSummary := strings.TrimSpace(input.RequestSummary)
	if len(requestSummary) > maxRequestSummaryLength {
		requestSummary = requestSummary[:maxRequestSummaryLength]
	}

	occurredAt := time.Now()
	if input.OccurredAt != nil {
		occurredAt = *input.OccurredAt
	}

	entry := &model.OperationLog{
		OperatorID:     input.OperatorID,
		OperatorName:   strings.TrimSpace(input.OperatorName),
		Module:         module,
		ResourceType:   strings.TrimSpace(input.ResourceType),
		ResourceID:     strings.TrimSpace(input.ResourceID),
		ResourceName:   strings.TrimSpace(input.ResourceName),
		Action:         action,
		Method:         method,
		Path:           path,
		ClientIP:       strings.TrimSpace(input.ClientIP),
		UserAgent:      strings.TrimSpace(input.UserAgent),
		RequestSummary: requestSummary,
		BeforeSnapshot: strings.TrimSpace(input.BeforeSnapshot),
		AfterSnapshot:  strings.TrimSpace(input.AfterSnapshot),
		ChangeDiff:     strings.TrimSpace(input.ChangeDiff),
		ResultSummary:  strings.TrimSpace(input.ResultSummary),
		StatusCode:     input.StatusCode,
		Success:        input.Success,
		TraceID:        strings.TrimSpace(input.TraceID),
		Signature:      strings.TrimSpace(input.Signature),
		OccurredAt:     occurredAt,
	}

	if err := s.repo.Create(ctx, entry); err != nil {
		s.logger.ErrorCtx(ctx, "create operation log failed", zap.Error(err))
		return nil, domainerrors.ErrOperationLogDatabase.Wrap(err)
	}

	return entry, nil
}

func (s *OperationLogService) GetByID(ctx context.Context, id uint) (*model.OperationLog, error) {
	if id == 0 {
		return nil, domainerrors.ErrOperationLogInvalidInput.WithMsg("id 不能为空")
	}

	entry, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domainerrors.ErrOperationLogDatabase.Wrap(err)
	}
	if entry == nil {
		return nil, domainerrors.ErrOperationLogNotFound
	}

	return entry, nil
}

func (s *OperationLogService) Paginate(ctx context.Context, page, pageSize int, input ListInput) ([]model.OperationLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	filters := repository.ListFilters{
		OperatorID:   input.OperatorID,
		OperatorName: strings.TrimSpace(input.OperatorName),
		Module:       strings.TrimSpace(input.Module),
		ResourceType: strings.TrimSpace(input.ResourceType),
		ResourceID:   strings.TrimSpace(input.ResourceID),
		Action:       strings.TrimSpace(input.Action),
		Method:       strings.TrimSpace(input.Method),
		Path:         strings.TrimSpace(input.Path),
		ClientIP:     strings.TrimSpace(input.ClientIP),
		TraceID:      strings.TrimSpace(input.TraceID),
		StartTime:    input.StartTime,
		EndTime:      input.EndTime,
		StatusCode:   input.StatusCode,
		MinStatus:    input.MinStatus,
		MaxStatus:    input.MaxStatus,
		Success:      input.Success,
	}

	rows, total, err := s.repo.Paginate(ctx, page, pageSize, filters)
	if err != nil {
		return nil, 0, domainerrors.ErrOperationLogDatabase.Wrap(err)
	}

	return rows, total, nil
}

func (s *OperationLogService) GetStats(ctx context.Context, input StatsInput) (*repository.OperationLogStats, error) {
	filters := repository.ListFilters{
		Module:    strings.TrimSpace(input.Module),
		StartTime: input.StartTime,
		EndTime:   input.EndTime,
	}
	stats, err := s.repo.GetStats(ctx, filters, input.Limit, repository.StatsOptions{
		FailureRateThreshold: input.FailureRateThreshold,
		MinSampleCount:       input.MinSampleCount,
	})
	if err != nil {
		return nil, domainerrors.ErrOperationLogDatabase.Wrap(err)
	}
	return stats, nil
}

func (s *OperationLogService) CleanupBefore(ctx context.Context, before time.Time) (int64, error) {
	deleted, err := s.repo.DeleteBefore(ctx, before)
	if err != nil {
		return 0, domainerrors.ErrOperationLogDatabase.Wrap(err)
	}
	return deleted, nil
}
