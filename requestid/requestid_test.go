package requestid

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestMiddlewareReusesValidID(t *testing.T) {
	var got string
	handler := Middleware()(func(w http.ResponseWriter, r *http.Request) {
		got = FromContext(r.Context())
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(Header, "req-123")
	rec := httptest.NewRecorder()

	handler(rec, req)

	if got != "req-123" {
		t.Fatalf("context request id = %q, want req-123", got)
	}
	if id := rec.Header().Get(Header); id != "req-123" {
		t.Fatalf("response request id = %q, want req-123", id)
	}
}

func TestMiddlewareReplacesInvalidID(t *testing.T) {
	var got string
	handler := Middleware()(func(w http.ResponseWriter, r *http.Request) {
		got = FromContext(r.Context())
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(Header, "bad id\r\ninjected")
	rec := httptest.NewRecorder()

	handler(rec, req)

	if got == "" || got == "bad id\r\ninjected" {
		t.Fatalf("invalid request id was not replaced: %q", got)
	}
	if strings.ContainsAny(got, " \r\n") {
		t.Fatalf("generated request id contains unsafe characters: %q", got)
	}
}

func TestGRPCPropagation(t *testing.T) {
	ctx := WithContext(context.Background(), "req-grpc")
	ctx = Inject(ctx)

	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		t.Fatal("missing outgoing metadata")
	}
	if got := md.Get(MetadataKey); len(got) != 1 || got[0] != "req-grpc" {
		t.Fatalf("outgoing request id = %v, want [req-grpc]", got)
	}

	incoming := metadata.NewIncomingContext(context.Background(), md)
	extracted := Extract(incoming)
	if got := FromContext(extracted); got != "req-grpc" {
		t.Fatalf("extracted request id = %q, want req-grpc", got)
	}
}

func TestUnaryServerInterceptorGeneratesID(t *testing.T) {
	interceptor := UnaryServerInterceptor()
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{}, func(ctx context.Context, _ any) (any, error) {
		if FromContext(ctx) == "" {
			t.Fatal("server interceptor did not inject request id")
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("interceptor: %v", err)
	}
}

func TestWithContextAddsLogField(t *testing.T) {
	var buf strings.Builder
	old := logx.Reset()
	defer func() {
		if old != nil {
			logx.SetWriter(old)
		}
	}()
	logx.SetWriter(logx.NewWriter(&buf))

	logx.WithContext(WithContext(context.Background(), "req-log")).Info("hello")

	if !strings.Contains(buf.String(), `"requestId":"req-log"`) {
		t.Fatalf("log missing requestId field:\n%s", buf.String())
	}
}
