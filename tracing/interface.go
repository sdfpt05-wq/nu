package tracing

import (
	"net/http"

	log "github.com/sirupsen/logrus"
)

type TracerInterface interface {
	IsEnabled() bool
	RecordEvent(name string, body map[string]interface{})
	StartTransaction(name string) *TransactionManager
	TraceRequest(path string, handler func(http.ResponseWriter, *http.Request)) (string, func(http.ResponseWriter, *http.Request))
	Shutdown()
}

type TransactionManagerInterface interface {
	RecordError(err error)
	RecordEvent(name string, body map[string]interface{})
	StartSegment(name string) TransactionSegment
	EndTransaction() bool
	NewGoroutine() TransactionManagerInterface
	AddLoggerHook(logger *log.Logger, levels []log.Level)
}
