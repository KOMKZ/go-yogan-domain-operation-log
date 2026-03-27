package repository

import "testing"

func TestOperationLogRepository_InterfaceExists(t *testing.T) {
	var _ OperationLogRepository = nil
	_ = (*OperationLogRepository)(nil)
}
