package gohttprouter

import (
	"fmt"
	"log"
	"regexp"
)

var fullPathStrRegex = regexp.MustCompile(`[^/]+`)

func setPaths(r *router, method HttpMethod, fullPathStr string) (*routerPath, error) {
	if len(fullPathStr) == 0 {
		return nil, fmt.Errorf("Route path cannot be an empty string for [%s]", method)
	}
	pathsStr := getPaths(fullPathStr)

	if len(pathsStr) == 0 {
		return nil, fmt.Errorf("Invalid route path provided for [%s] %s", method, fullPathStr)
	}

	var (
		currPath    *routerPath
		hasCurrPath bool
	)
	nextPathsList := r.paths

	for _, pathStr := range pathsStr {
		isDynamic := isDynamicPath(pathStr)
		currPathKey := pathStr
		if isDynamic {
			currPathKey = DynamicPathPrefix
		}

		if currPath, hasCurrPath = nextPathsList[currPathKey]; !hasCurrPath {
			currPath = createPath(pathStr, method, isDynamic)
		}

		nextPathsList[currPathKey] = currPath
		nextPathsList = currPath.nextPaths
	}

	if _, hasExistingHandler := currPath.httpHandler[method]; hasExistingHandler {
		log.Fatal(fmt.Sprintf("%s method already handled for %s route", method, fullPathStr))
	}

	currPath.servable = true

	return currPath, nil
}

func getPaths(path string) (s []string) {
	if path == "/" {
		return []string{"/"}
	}
	matches := append([]string{"/"}, fullPathStrRegex.FindAllString(path, -1)...)

	return matches
}

func _getPathHandlers(nextPaths map[string]*routerPath, method HttpMethod, pathsStr []string) (HttpHandler, []httpMiddlewareHandler, []string) {
	var (
		currPath    *routerPath
		hasCurrPath bool
	)

	dynamicVars := make([]string, 0)

	for _, pathStr := range pathsStr {
		currPath, hasCurrPath = nextPaths[pathStr]
		if !hasCurrPath {
			if dynamicPath, hasDynamicPath := nextPaths[DynamicPathPrefix]; hasDynamicPath {
				currPath = dynamicPath
				dynamicVars = append(dynamicVars, dynamicPath.value, pathStr)
			} else {
				return notFoundHttpHandler, []httpMiddlewareHandler{}, dynamicVars
			}
		}

		nextPaths = currPath.nextPaths
	}

	if currPath.servable {
		if handler, ok := currPath.httpHandler[method]; ok {
			mwHandlers, _ := currPath.mwHandlers[method]
			return handler, mwHandlers, dynamicVars
		}
	}

	return notFoundHttpHandler, []httpMiddlewareHandler{}, dynamicVars
}

func getPathHandlers(r *router, method HttpMethod, fullPathStr string) (HttpHandler, []httpMiddlewareHandler, []string) {
	pathsStr := getPaths(fullPathStr)

	return _getPathHandlers(r.paths, method, pathsStr)
}

func createPath(pathStr string, method HttpMethod, isDynamic bool) *routerPath {
	if isDynamic {
		pathStr = string(([]rune(pathStr))[1:])
	}
	path := &routerPath{
		value:       pathStr,
		servable:    false,
		dynamic:     isDynamic,
		nextPaths:   make(map[string]*routerPath),
		httpHandler: make(map[HttpMethod]HttpHandler),
		mwHandlers:  make(map[HttpMethod][]httpMiddlewareHandler),
	}

	return path
}

func isDynamicPath(pathStr string) bool {
	return pathStr[0] == []byte(DynamicPathPrefix)[0]
}
