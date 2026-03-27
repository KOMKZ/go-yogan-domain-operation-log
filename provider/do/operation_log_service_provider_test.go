package do

import (
	"context"
	"testing"
	"time"

	"github.com/KOMKZ/go-yogan-domain-operation-log/model"
	"github.com/KOMKZ/go-yogan-domain-operation-log/repository"
	"github.com/KOMKZ/go-yogan-domain-operation-log/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
)

type stubOperationLogRepo struct{}

var _ repository.OperationLogRepository = (*stubOperationLogRepo)(nil)

func (s *stubOperationLogRepo) Create(ctx context.Context, entry *model.OperationLog) error {
	return nil
}

func (s *stubOperationLogRepo) FindByID(ctx context.Context, id uint) (*model.OperationLog, error) {
	return nil, nil
}

func (s *stubOperationLogRepo) Paginate(ctx context.Context, page, pageSize int, filters repository.ListFilters) ([]model.OperationLog, int64, error) {
	return nil, 0, nil
}

func (s *stubOperationLogRepo) GetStats(ctx context.Context, filters repository.ListFilters, limit int, opts repository.StatsOptions) (*repository.OperationLogStats, error) {
	return &repository.OperationLogStats{}, nil
}

func (s *stubOperationLogRepo) DeleteBefore(ctx context.Context, before time.Time) (int64, error) {
	return 0, nil
}

func TestProvideOperationLogService_Success(t *testing.T) {
	injector := do.New()
	do.ProvideNamedValue(injector, "operation_log", logger.GetLogger("operation_log_test"))
	do.Provide(injector, func(i do.Injector) (repository.OperationLogRepository, error) {
		return &stubOperationLogRepo{}, nil
	})
	do.Provide(injector, ProvideOperationLogService)

	svc, err := do.Invoke[*service.OperationLogService](injector)
	if err != nil {
		t.Fatalf("ProvideOperationLogService err = %v", err)
	}
	if svc == nil {
		t.Fatal("service should not be nil")
	}
}

func TestProvideOperationLogService_MissingRepo(t *testing.T) {
	injector := do.New()
	do.Provide(injector, ProvideOperationLogService)

	_, err := do.Invoke[*service.OperationLogService](injector)
	if err == nil {
		t.Fatal("expected error for missing repo dependency")
	}
}
