package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	domainerrors "github.com/KOMKZ/go-yogan-domain-operation-log/errors"
	"github.com/KOMKZ/go-yogan-domain-operation-log/model"
	"github.com/KOMKZ/go-yogan-domain-operation-log/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
)

type mockOperationLogRepo struct {
	mu          sync.RWMutex
	entries     map[uint]*model.OperationLog
	nextID      uint
	createErr   error
	findErr     error
	paginateErr error
}

func newMockOperationLogRepo() *mockOperationLogRepo {
	return &mockOperationLogRepo{
		entries: make(map[uint]*model.OperationLog),
		nextID:  1,
	}
}

var _ repository.OperationLogRepository = (*mockOperationLogRepo)(nil)

func (m *mockOperationLogRepo) Create(_ context.Context, entry *model.OperationLog) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if entry.ID == 0 {
		entry.ID = m.nextID
		m.nextID++
	}
	cp := *entry
	m.entries[entry.ID] = &cp
	return nil
}

func (m *mockOperationLogRepo) FindByID(_ context.Context, id uint) (*model.OperationLog, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	entry, ok := m.entries[id]
	if !ok {
		return nil, nil
	}
	cp := *entry
	return &cp, nil
}

func (m *mockOperationLogRepo) Paginate(_ context.Context, _ int, _ int, _ repository.ListFilters) ([]model.OperationLog, int64, error) {
	if m.paginateErr != nil {
		return nil, 0, m.paginateErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	rows := make([]model.OperationLog, 0, len(m.entries))
	for _, entry := range m.entries {
		rows = append(rows, *entry)
	}
	return rows, int64(len(rows)), nil
}

func (m *mockOperationLogRepo) GetStats(_ context.Context, _ repository.ListFilters, _ int, _ repository.StatsOptions) (*repository.OperationLogStats, error) {
	return &repository.OperationLogStats{}, nil
}

func (m *mockOperationLogRepo) DeleteBefore(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

func TestOperationLogService_CreateSuccess(t *testing.T) {
	repo := newMockOperationLogRepo()
	svc := NewOperationLogService(repo, logger.GetLogger("operation_log_test"))

	entry, err := svc.Create(context.Background(), CreateInput{
		OperatorID:     1,
		OperatorName:   "admin",
		Module:         "member",
		Action:         "create",
		Method:         "POST",
		Path:           "/api/admin/members",
		RequestSummary: "{\"name\":\"A\"}",
		StatusCode:     200,
		Success:        true,
	})
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if entry.ID == 0 {
		t.Fatal("entry.ID should not be zero")
	}
	if entry.Module != "member" {
		t.Fatalf("entry.Module = %s, want member", entry.Module)
	}
}

func TestOperationLogService_CreateInvalidOperator(t *testing.T) {
	repo := newMockOperationLogRepo()
	svc := NewOperationLogService(repo, logger.GetLogger("operation_log_test"))

	_, err := svc.Create(context.Background(), CreateInput{OperatorID: 0})
	if err == nil {
		t.Fatal("expected error when operator_id is zero")
	}
	if !errors.Is(err, domainerrors.ErrOperationLogInvalidInput) {
		t.Fatalf("err = %v, want ErrOperationLogInvalidInput", err)
	}
}

func TestOperationLogService_GetByIDNotFound(t *testing.T) {
	repo := newMockOperationLogRepo()
	svc := NewOperationLogService(repo, logger.GetLogger("operation_log_test"))

	_, err := svc.GetByID(context.Background(), 999)
	if !errors.Is(err, domainerrors.ErrOperationLogNotFound) {
		t.Fatalf("err = %v, want ErrOperationLogNotFound", err)
	}
}

func TestOperationLogService_PaginateAppliesDefaults(t *testing.T) {
	repo := newMockOperationLogRepo()
	svc := NewOperationLogService(repo, logger.GetLogger("operation_log_test"))

	_, _ = svc.Create(context.Background(), CreateInput{
		OperatorID:   1,
		OperatorName: "admin",
		Module:       "option",
		Action:       "update",
		Method:       "PUT",
		Path:         "/api/admin/options/1",
		OccurredAt:   ptrTime(time.Now()),
	})

	rows, total, err := svc.Paginate(context.Background(), 0, 0, ListInput{})
	if err != nil {
		t.Fatalf("Paginate() err = %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("total=%d len=%d, want 1/1", total, len(rows))
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
