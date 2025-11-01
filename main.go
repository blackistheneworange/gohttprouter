package gohttprouter

import (
	"fmt"
	"net/http"
)

// type check
var _ routerActions = (*router)(nil)

func notFoundHttpHandler(w HttpResponseWriter, r *HttpRequest) {
	http.NotFound(w, r)
}

func serve(router *router) HttpHandler {
	return func(w HttpResponseWriter, r *HttpRequest) {
		httpHandler, mwHandlers, dynamicVars := getPathHandlers(router, HttpMethod(r.Method), r.URL.Path)

		for i := 0; i < len(dynamicVars); i += 2 {
			r.SetPathValue(dynamicVars[i], dynamicVars[i+1])
		}

		if len(mwHandlers) > 0 {
			handleHttpMiddleware(w, r, mwHandlers, httpHandler)
		} else {
			httpHandler(w, r)
		}
	}
}

func (router *router) Register() {
	http.HandleFunc("/", serve(router))
}

func (r *router) GET(pathStr string, handlers ...any) {
	handleMethod(r, HttpGet, pathStr, handlers)
}

func (r *router) POST(pathStr string, handlers ...any) {
	handleMethod(r, HttpPost, pathStr, handlers)
}

func (r *router) PUT(pathStr string, handlers ...any) {
	handleMethod(r, HttpPut, pathStr, handlers)
}

func (r *router) PATCH(pathStr string, handlers ...any) {
	handleMethod(r, HttpPatch, pathStr, handlers)
}

func (r *router) DELETE(pathStr string, handlers ...any) {
	handleMethod(r, HttpDelete, pathStr, handlers)
}

func handleMethod(r *router, method HttpMethod, pathStr string, handlers []any) {
	if len(handlers) == 0 {
		logFatal(fmt.Sprintf("No http handler provided for [%s] %s route", method, pathStr))
	}

	path, pathsErr := setPaths(r, method, pathStr)
	if pathsErr != nil {
		logFatal(pathsErr)
	}

	for i := 0; i < len(handlers)-1; i++ {
		if assertedMethod, ok := handlers[i].(func(HttpResponseWriter, *HttpRequest, NextFunction)); ok {
			path.mwHandlers[method] = append(path.mwHandlers[method], httpMiddlewareHandler(assertedMethod))
		} else {
			logFatal(fmt.Sprintf("Invalid middleware handler for [%s] %s route > Must match function signature func (http.ResponseWriter, *http.HttpRequest, router.NextFunction) {}", method, pathStr))
		}
	}

	if assertedMethod, ok := handlers[len(handlers)-1].(func(HttpResponseWriter, *HttpRequest)); ok {
		path.httpHandler[method] = HttpHandler(assertedMethod)
	} else {
		logFatal(fmt.Sprintf("Invalid http handler for [%s] %s route > Must match function signature func (http.HttpResponseWriter, *http.HttpRequest) {}", method, pathStr))
	}
}

func (router *router) ServeHTTP(w HttpResponseWriter, r *HttpRequest) {
	serve(router)(w, r)
}

func NewRouter() *router {
	return &router{
		paths: make(map[string]*routerPath),
	}
}
