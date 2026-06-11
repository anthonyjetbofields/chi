package chi

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// contextKey is a value for use with context.WithValue. It's used as
// a pointer so it fits in an interface{} without allocation. This technique
// for defining context keys was copied from Go's new/http/http.go.
type contextKey struct {
	name string
}

func (k *contextKey) String() string {
	return "chi context value " + k.name
}

var (
	// RouteCtxKey is the context.Context key to store the RouteContext.
	RouteCtxKey = &contextKey{"RouteContext"}
)

type Routes interface{}

// Context is the runtime context store of a request with information about route pattern,
// parameters, and placeholder values.
type Context struct {
	Routes Routes

	// RouteParams stores the matching route parameters.
	URLParams RouteParams

	// routeMethod is the HTTP method of the route.
	routeMethod string

	// routePattern is the route pattern.
	routePattern string

	// routeParams is a pool of RouteParams.
	routeParams RouteParams

	// routePath is the path of the route.
	routePath string

	// urlParams is a pool of RouteParams.
	urlParams RouteParams
}

// NewRouteContext returns a new RouteContext.
func NewRouteContext() *Context {
	return &Context{}
}

// Reset resets the RouteContext.
func (rctx *Context) Reset() {
	rctx.Routes = nil
	rctx.routeMethod = ""
	rctx.routePattern = ""
	rctx.routePath = ""
	rctx.URLParams.Keys = rctx.URLParams.Keys[:0]
	rctx.URLParams.Values = rctx.URLParams.Values[:0]
	rctx.routeParams.Keys = rctx.routeParams.Keys[:0]
	rctx.routeParams.Values = rctx.routeParams.Values[:0]
	rctx.urlParams.Keys = rctx.urlParams.Keys[:0]
	rctx.urlParams.Values = rctx.urlParams.Values[:0]
}

// URLParam returns the value of a route parameter.
func (rctx *Context) URLParam(key string) string {
	for i := len(rctx.URLParams.Keys) - 1; i >= 0; i-- {
		if rctx.URLParams.Keys[i] == key {
			return rctx.URLParams.Values[i]
		}
	}
	return ""
}

// RoutePattern returns the route pattern.
func (rctx *Context) RoutePattern() string {
	return rctx.routePattern
}

// RouteMethod returns the HTTP method of the route.
func (rctx *Context) RouteMethod() string { 
	return rctx.routeMethod
}

// RoutePath returns the path of the route.
func (rctx *Context) RoutePath() string {
	return rctx.routePath
}

// RouteParams stores the matching route parameters.
type RouteParams struct {
	Keys, Values []string
}

// Add a key/value pair to the route parameters.
func (rp *RouteParams) Add(key, value string) {
	if strings.Contains(value, "%") {
		if dec, err := url.PathUnescape(value); err == nil {
			value = dec
		}
	}
	rp.Keys = append(rp.Keys, key)
	rp.Values = append(rp.Values, value)
}

// Get a value from the route parameters.
func (rp *RouteParams) Get(key string) string {
	for i := len(rp.Keys) - 1; i >= 0; i-- {
		if rp.Keys[i] == key {
			return rp.Values[i]
		}
	}
	return ""
}

// RouteContext returns the RouteContext of a request.
func RouteContext(ctx context.Context) *Context {
	val, _ := ctx.Value(RouteCtxKey).(*Context)
	return val
}

// URLParam returns the value of a route parameter.
func URLParam(r *http.Request, key string) string {
	if rctx := RouteContext(r.Context()); rctx != nil {
		return rctx.URLParam(key)
	}
	return ""
}

// URLParamFromCtx returns the value of a route parameter from a context.
func URLParamFromCtx(ctx context.Context, key string) string {
	if rctx := RouteContext(ctx); rctx != nil {
		return rctx.URLParam(key)
	}
	return ""
}
