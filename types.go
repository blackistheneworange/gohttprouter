package gohttprouter

import (
	"net/http"
)

// http
type HttpHandler func(http.ResponseWriter, *http.Request)
type HttpMethod string
type HttpResponseWriter = http.ResponseWriter
type HttpRequest = http.Request

// router
type routerActions interface {
	GET(string, ...any)
	POST(string, ...any)
	PUT(string, ...any)
	PATCH(string, ...any)
	DELETE(string, ...any)
}
type router struct {
	paths map[string]*routerPath
}
type routerPath struct {
	value       string
	servable    bool
	dynamic     bool
	nextPaths   map[string]*routerPath
	httpHandler map[HttpMethod]HttpHandler
	mwHandlers  map[HttpMethod][]httpMiddlewareHandler
}

// middleware
type NextFunction func(HttpResponseWriter, *HttpRequest)
type httpMiddlewareActions interface {
	Next(HttpResponseWriter, *HttpRequest)
}
type httpMiddleware struct {
	nextMwHandlers    []httpMiddlewareHandler
	httpHandler       HttpHandler
	nextMwHandlersLen int
	nextMwHandlerIdx  int
}
type httpMiddlewareHandler func(HttpResponseWriter, *HttpRequest, NextFunction)
