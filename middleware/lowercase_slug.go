package middleware

import (
	"strings"

	"go.laravel.com/web"
)

// LowercaseSlug lowercases the slug before validation, because the validator
// checks the raw input rather than the struct's transform:"lowercase" value...
type LowercaseSlug struct{}

func (LowercaseSlug) Handle(r *web.Request, next web.Next) *web.Response {
	r.Transform(func(key string, value any) any {
		if slug, ok := value.(string); ok && key == "slug" {
			return strings.ToLower(slug)
		}

		return value
	})

	return next(r)
}
