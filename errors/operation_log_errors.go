package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

const ModuleOperationLog = 39

var (
	ErrOperationLogNotFound = errcode.Register(errcode.New(
		ModuleOperationLog, 1001, "operation_log",
		"error.operation_log.not_found", "操作日志不存在",
		http.StatusNotFound,
	))

	ErrOperationLogInvalidInput = errcode.Register(errcode.New(
		ModuleOperationLog, 1002, "operation_log",
		"error.operation_log.invalid_input", "操作日志参数非法",
		http.StatusBadRequest,
	))

	ErrOperationLogDatabase = errcode.Register(errcode.New(
		ModuleOperationLog, 1003, "operation_log",
		"error.operation_log.database", "操作日志数据库错误",
		http.StatusInternalServerError,
	))
)
