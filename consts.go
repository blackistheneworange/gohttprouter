package gohttprouter

import (
	"net/http"
)

const (
	DynamicPathPrefix string = ":"
)

const (
	HttpGet    HttpMethod = http.MethodGet
	HttpPost   HttpMethod = http.MethodPost
	HttpPut    HttpMethod = http.MethodPut
	HttpPatch  HttpMethod = http.MethodPatch
	HttpDelete HttpMethod = http.MethodDelete
)
