package tracing

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"

	"github.com/newrelic/go-agent/v3/newrelic"
	log "github.com/sirupsen/logrus"
)

type NewRelicIntegration struct {
	Enabled     bool
	Logger      log.FieldLogger
	Application *newrelic.Application
}

type TransactionManager struct {
	NewRelicIntegration
	Hooks       []*Hook
	Transaction *newrelic.Transaction
}

type TransactionSegment interface {
	End()
}

func (integration *NewRelicIntegration) IsEnabled() bool {
	return integration.Enabled
}

func (integration *NewRelicIntegration) TraceRequest(path string, handler func(http.ResponseWriter, *http.Request)) (string, func(http.ResponseWriter, *http.Request)) {
	if integration.Enabled {
		return newrelic.WrapHandleFunc(integration.Application, path, handler)
	} else {
		integration.Logger.Warningf("Tracing disabled, unable to wrap router for path %s", path)
	}
	return path, handler
}

func (integration *NewRelicIntegration) RecordEvent(name string, body map[string]interface{}) {
	if integration.Enabled {
		integration.Application.RecordCustomEvent(name, body)
	} else {
		integration.Logger.Warningf("Tracing disabled, Custom event %s - %v", name, body)
	}
}

func (manager *TransactionManager) RecordError(err error) {
	if manager.Enabled {
		txn := manager.Transaction
		if txn == nil {
			txn = manager.Application.StartTransaction("Error Reporting Txn")
			defer txn.End()
		}
		txn.NoticeError(err)
	} else {
		manager.Logger.WithError(err).Warning("Tracing disabled, Cannot report error")
	}
}

func (manager *TransactionManager) StartSegment(name string) TransactionSegment {
	if manager.Enabled && manager.Transaction != nil {
		txn := manager.Transaction
		return txn.StartSegment(name)
	}
	return nil
}

func (manager *TransactionManager) NewGoroutine() TransactionManagerInterface {
	var txn *newrelic.Transaction
	if manager.Enabled && manager.Transaction != nil {
		txn = manager.Transaction.NewGoroutine()
	}
	return &TransactionManager{
		NewRelicIntegration: manager.NewRelicIntegration,
		Transaction:         txn,
	}
}

func (integration *NewRelicIntegration) StartTransaction(name string) *TransactionManager {
	if integration.Enabled {
		transaction := integration.Application.StartTransaction(name)
		return &TransactionManager{
			NewRelicIntegration: *integration,
			Transaction:         transaction,
		}
	} else {
		integration.Logger.Errorf("Tracing disabled, Cannot start transaction in newrelic: %s", name)
	}
	return &TransactionManager{
		NewRelicIntegration: *integration,
		Transaction:         nil,
	}
}

func (integration *NewRelicIntegration) Shutdown() {
	if integration.Enabled {
		integration.Application.Shutdown(time.Second * 30)
	}
}

func (manager *TransactionManager) EndTransaction() bool {
	if manager.Enabled && manager.Transaction != nil {
		manager.RemoveLoggerHooks()
		manager.Transaction.End()
		manager.Transaction = nil
		return true
	}
	return false
}

func (manager *TransactionManager) RemoveLoggerHooks() {
	for _, hook := range manager.Hooks {
		newHooks := make(log.LevelHooks)
		for level, hooks := range hook.Logger.Hooks {
			for _, hookAssignment := range hooks {
				// Check if hook belongs to this transaction
				if candidateHook, ok := hookAssignment.(*Hook); ok {
					// Compare the manager addresses
					if candidateHook.Manager == manager {
						continue
					}
				}
				newHooks[level] = append(newHooks[level], hookAssignment)
			}
		}
		hook.Logger.ReplaceHooks(newHooks)
	}
}

type Hook struct {
	Logger  *log.Logger
	levels  []log.Level
	Manager *TransactionManager
}

func (hook *Hook) Levels() []log.Level {
	return hook.levels
}

func (hook *Hook) Fire(entry *log.Entry) error {
	// Report error to new relic from logs text
	if hook.Manager != nil && hook.Manager.Enabled && hook.Manager.Transaction != nil {
		txn := hook.Manager.Transaction
		msg := entry.Message
		for key, value := range entry.Data {
			if key == log.ErrorKey {
				msg += fmt.Sprintf(" - %s", value)
			}
			txn.AddAttribute(key, value)
		}
		txn.NoticeError(errors.New(msg))
	}
	return nil
}

func (manager *TransactionManager) AddLoggerHook(logger *log.Logger, levels []log.Level) {
	if manager.Enabled && manager.Transaction != nil {
		hook := &Hook{
			Logger:  logger,
			levels:  levels,
			Manager: manager,
		}
		logger.AddHook(hook)
		manager.Hooks = append(manager.Hooks, hook)
	}
}

func NewTracer(appName *string, licenseKey *string) *NewRelicIntegration {
	var integration NewRelicIntegration
	enabled := !(appName == nil || licenseKey == nil)
	logger := log.StandardLogger().WithField("Service", "New Relic Tracer")
	if enabled {
		app, err := newrelic.NewApplication(
			newrelic.ConfigAppName(*appName),
			newrelic.ConfigLicense(*licenseKey),
			newrelic.ConfigDistributedTracerEnabled(true),
		)
		if err != nil {
			return &integration
		}

		err = app.WaitForConnection(time.Second * 10)
		if err != nil {
			logger.Warningf("Timeout connecting application to new relic")
		}

		return &NewRelicIntegration{Enabled: true, Application: app, Logger: logger}
	} else {
		logger.Warningf("New Relic Tracing has been disabled")
	}
	return &NewRelicIntegration{Enabled: false, Application: nil, Logger: logger}
}

var (
	initOnce       sync.Once
	tracerInstance *NewRelicIntegration
)

func GetTracerInstance() TracerInterface {
	initOnce.Do(func() {
		var appNm, licence *string
		appName, mErr := config.Get("NEW_RELIC_APP_NAME")
		if mErr != nil {
			appNm = nil
		} else {
			appNm = &appName
		}

		licenceKey, mErr := config.Get("NEW_RELIC_APP_LICENSE")
		if mErr != nil {
			licence = nil
		} else {
			licence = &licenceKey
		}
		tracerInstance = NewTracer(appNm, licence)
	})
	return tracerInstance
}

func NewTracedRequest(txn *newrelic.Transaction, req *http.Request) (*http.Response, error) {
	client := &http.Client{}
	client.Transport = newrelic.NewRoundTripper(client.Transport)
	req = newrelic.RequestWithTransactionContext(req, txn)
	return client.Do(req)
}

// GetTransactionFromRequest returns a transaction from the request context
func GetTransactionFromRequest(r *http.Request) *newrelic.Transaction {
	// @todo: This is a hack to get the transaction from the request context
	txn := newrelic.FromContext(r.Context())
	return txn
}

func NewManagerFromRequest(r *http.Request, logger *log.Logger) *TransactionManager {
	txn := GetTransactionFromRequest(r)
	return &TransactionManager{
		NewRelicIntegration: NewRelicIntegration{Enabled: true, Application: nil, Logger: logger},
		Transaction:         txn,
	}
}
