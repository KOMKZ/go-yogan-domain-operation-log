package do

import (
	"github.com/KOMKZ/go-yogan-domain-operation-log/repository"
	"github.com/KOMKZ/go-yogan-domain-operation-log/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

func ProvideOperationLogRepository(i do.Injector) (repository.OperationLogRepository, error) {
	db, err := do.Invoke[*gorm.DB](i)
	if err != nil {
		return nil, err
	}
	return repository.NewOperationLogMySQLRepository(db), nil
}

func ProvideOperationLogService(i do.Injector) (*service.OperationLogService, error) {
	repo, err := do.Invoke[repository.OperationLogRepository](i)
	if err != nil {
		return nil, err
	}
	log := do.MustInvokeNamed[*logger.CtxZapLogger](i, "operation_log")
	return service.NewOperationLogService(repo, log), nil
}
