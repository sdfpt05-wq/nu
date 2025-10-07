package router

import (
	"net/http"

	"azure.com/novek/nu_device_manager/tracing"
	"github.com/gorilla/mux"
)

const (
	HTTPTimeout = "PROXY_IDLE_TIMEOUT"
)

type TracedRouter struct {
	Router *mux.Router
	Tracer tracing.TracerInterface
}

func (tr *TracedRouter) Handle(path string, handler http.HandlerFunc) *mux.Route {
	_, tracedHandler := tr.Tracer.TraceRequest(path, handler)
	return tr.Router.HandleFunc(path, tracedHandler)
}
