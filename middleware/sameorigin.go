package middleware

import (
	"net/http"
	"net/url"

	"go.laravel.com/web"
)

// SameOrigin rejects state-changing requests whose Origin header names a
// different host than the Host header, replacing the fleet-hub guard for
// cookie-authenticated API calls. Requests without an Origin (curl, tests)
// pass, as do safe methods.
type SameOrigin struct{}

func (SameOrigin) Handle(r *web.Request, next web.Next) *web.Response {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return next(r)
	}

	origin := r.Header.Get("Origin")
	if origin == "" {
		return next(r)
	}

	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host != r.Host {
		return web.Abortf(http.StatusForbidden, "cross-origin request rejected")
	}

	return next(r)
}
