package chi

import (
	"context"
	"net/http"
	"strings"
)

type Router interface {
	http.Handler
	Get(pattern string, h http.HandlerFunc)
}

type route struct {
	pattern string
	handler http.HandlerFunc
}

type router struct {
	routes []route
}

func NewRouter() Router {
	return &router{}
}

func (r *router) Get(pattern string, h http.HandlerFunc) {
	r.routes = append(r.routes, route{pattern: pattern, handler: h})
}

func (r *router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	for _, rt := range r.routes {
		rctx := NewRouteContext()
		matched := false

		if strings.Contains(rt.pattern, "{") {
			parts := strings.Split(rt.pattern, "/")
			reqParts := strings.Split(req.URL.Path, "/")
			if len(parts) == len(reqParts) {
				matched = true
				for i := range parts {
					if strings.HasPrefix(parts[i], "{") && strings.HasSuffix(parts[i], "}") {
						key := parts[i][1 : len(parts[i])-1]
						rctx.URLParams.Add(key, reqParts[i])
					} else if parts[i] != reqParts[i] {
						matched = false
						break
					}
				}
			}
		} else if strings.HasSuffix(rt.pattern, "/*") {
			prefix := strings.TrimSuffix(rt.pattern, "/*")
			if strings.HasPrefix(req.URL.Path, prefix+"/") {
				matched = true
				val := strings.TrimPrefix(req.URL.Path, prefix+"/")
				rctx.URLParams.Add("*", val)
			}
		} else {
			if req.URL.Path == rt.pattern {
				matched = true
			}
		}

		if matched {
			ctx := context.WithValue(req.Context(), RouteCtxKey, rctx)
			rt.handler(w, req.WithContext(ctx))
			return
		}
	}
	http.NotFound(w, req)
}
