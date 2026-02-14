package router

import (
	"context"
	"net/http"
	"regexp"
	"strings"
)

type contextKey string

const paramsKey contextKey = "routeParams"

// Route holds a compiled pattern and its handler.
type Route struct {
	method  string
	pattern *regexp.Regexp
	names   []string
	handler http.Handler
}

// Router is a lightweight HTTP router with path parameter support.
type Router struct {
	routes     []Route
	middleware []func(http.Handler) http.Handler
	notFound   http.Handler
}

// New creates a new Router.
func New() *Router {
	return &Router{
		notFound: http.NotFoundHandler(),
	}
}

// Use adds middleware that wraps all routes.
func (rt *Router) Use(mw func(http.Handler) http.Handler) {
	rt.middleware = append(rt.middleware, mw)
}

// Handle registers a handler for the given method and pattern.
// Pattern supports {name} placeholders, e.g. "/api/projects/{project_hash}/snapshots".
func (rt *Router) Handle(method, pattern string, handler http.Handler) {
	names, re := compilePattern(pattern)
	rt.routes = append(rt.routes, Route{
		method:  method,
		pattern: re,
		names:   names,
		handler: handler,
	})
}

// HandleFunc registers a HandlerFunc for the given method and pattern.
func (rt *Router) HandleFunc(method, pattern string, handler http.HandlerFunc) {
	rt.Handle(method, pattern, handler)
}

// ServeHTTP implements http.Handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Build the final handler with middleware chain
	var handler http.Handler

	for _, route := range rt.routes {
		if route.method != r.Method {
			continue
		}
		matches := route.pattern.FindStringSubmatch(r.URL.Path)
		if matches == nil {
			continue
		}

		// Extract path parameters
		params := make(map[string]string)
		for i, name := range route.names {
			if i+1 < len(matches) {
				params[name] = matches[i+1]
			}
		}

		ctx := context.WithValue(r.Context(), paramsKey, params)
		r = r.WithContext(ctx)
		handler = route.handler
		break
	}

	if handler == nil {
		handler = rt.notFound
	}

	// Apply middleware in reverse order (outermost first)
	for i := len(rt.middleware) - 1; i >= 0; i-- {
		handler = rt.middleware[i](handler)
	}

	handler.ServeHTTP(w, r)
}

// Param extracts a named path parameter from the request context.
func Param(r *http.Request, name string) string {
	params, ok := r.Context().Value(paramsKey).(map[string]string)
	if !ok {
		return ""
	}
	return params[name]
}

// compilePattern turns a path pattern like "/api/projects/{project_hash}"
// into a regexp and extracts parameter names.
func compilePattern(pattern string) ([]string, *regexp.Regexp) {
	var names []string
	var reStr strings.Builder
	reStr.WriteString("^")

	i := 0
	for i < len(pattern) {
		if pattern[i] == '{' {
			end := strings.IndexByte(pattern[i:], '}')
			if end == -1 {
				// Malformed pattern, treat rest as literal
				reStr.WriteString(regexp.QuoteMeta(pattern[i:]))
				break
			}
			name := pattern[i+1 : i+end]
			names = append(names, name)
			reStr.WriteString("([^/]+)")
			i += end + 1
		} else {
			reStr.WriteString(regexp.QuoteMeta(string(pattern[i])))
			i++
		}
	}

	reStr.WriteString("$")
	return names, regexp.MustCompile(reStr.String())
}
