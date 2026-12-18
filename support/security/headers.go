package security

import (
	"fmt"
	"time"

	"go.laravel.com/web"
)

type Headers struct {
	Debug bool
}

func (h Headers) Handle(r *web.Request, next web.Next) *web.Response {
	start := time.Now()
	res := next(r)

	res.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	res.Header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	res.Header.Set("X-Permitted-Cross-Domain-Policies", "none")

	if h.Debug {
		res.Header.Set("Server-Timing", fmt.Sprintf("app;dur=%d", time.Since(start).Milliseconds()))
	}

	return res
}
