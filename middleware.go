package gohttprouter

// type check
var _ httpMiddlewareActions = (*httpMiddleware)(nil)

func handleHttpMiddleware(w HttpResponseWriter, r *HttpRequest, mwHandlers []httpMiddlewareHandler, httpHandler HttpHandler) {
	mw := &httpMiddleware{
		nextMwHandlers: mwHandlers,
		httpHandler:    httpHandler,
	}
	mw.nextMwHandlersLen = len(mw.nextMwHandlers)
	mw.nextMwHandlerIdx = 0

	mw.Next(w, r)
}

func (mw *httpMiddleware) Next(w HttpResponseWriter, r *HttpRequest) {
	if mw.nextMwHandlerIdx == mw.nextMwHandlersLen {
		mw.httpHandler(w, r)
		return
	}

	nextMwHandler := mw.nextMwHandlers[mw.nextMwHandlerIdx]
	mw.nextMwHandlerIdx += 1

	nextMwHandler(w, r, mw.Next)
}
