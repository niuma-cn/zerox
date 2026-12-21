package i18n

import (
	"context"
	"net/http"
	"strings"
)

const Header = "Accept-Language"

type langKey struct{}

func WithLang(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, langKey{}, lang)
}

func LangFromContext(ctx context.Context) string {
	if ctx == nil {
		return DefaultLang
	}

	lang, ok := ctx.Value(langKey{}).(string)
	if !ok || strings.TrimSpace(lang) == "" {
		return DefaultLang
	}
	return lang
}

func Middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lang := strings.TrimSpace(r.Header.Get(Header))
		if lang == "" {
			lang = DefaultLang
		}

		next(w, r.WithContext(WithLang(r.Context(), lang)))
	}
}
