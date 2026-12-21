package requestid

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	Header      = "X-Request-Id"
	MetadataKey = "x-request-id"
	LogFieldKey = "requestId"

	maxLength = 128
)

type contextKey struct{}

func New() string {
	return uuid.NewString()
}

func FromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	id, _ := ctx.Value(contextKey{}).(string)
	return id
}

func WithContext(ctx context.Context, id string) context.Context {
	id = normalize(id)
	if id == "" {
		id = New()
	}

	ctx = context.WithValue(ctx, contextKey{}, id)
	return logx.ContextWithFields(ctx, logx.Field(LogFieldKey, id))
}

func SetHeader(w http.ResponseWriter, ctx context.Context) string {
	id := FromContext(ctx)
	if id == "" {
		id = New()
	}

	w.Header().Set(Header, id)
	return id
}

func Middleware() rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id := normalize(r.Header.Get(Header))
			if id == "" {
				id = New()
			}

			w.Header().Set(Header, id)
			next(w, r.WithContext(WithContext(r.Context(), id)))
		}
	}
}

func Inject(ctx context.Context) context.Context {
	id := FromContext(ctx)
	if id == "" {
		ctx = WithContext(ctx, New())
		id = FromContext(ctx)
	}

	return metadata.AppendToOutgoingContext(ctx, MetadataKey, id)
}

func Extract(ctx context.Context) context.Context {
	if FromContext(ctx) != "" {
		return ctx
	}

	id := ""
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		for _, value := range md.Get(MetadataKey) {
			if id = normalize(value); id != "" {
				break
			}
		}
	}
	if id == "" {
		id = New()
	}

	return WithContext(ctx, id)
}

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		return handler(Extract(ctx), req)
	}
}

func normalize(id string) string {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > maxLength {
		return ""
	}

	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '.', c == '_', c == '-', c == ':':
		default:
			return ""
		}
	}

	return id
}
