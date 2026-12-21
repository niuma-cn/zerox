package accesslog

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/niuma-cn/zerox/requestid"
)

func TestMiddlewareLogsMetadataOnly(t *testing.T) {
	var buf bytes.Buffer
	old := logx.Reset()
	defer func() {
		if old != nil {
			logx.SetWriter(old)
		}
	}()
	logx.SetWriter(logx.NewWriter(&buf))

	handler := Middleware(DefaultSlowThreshold)(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	req := httptest.NewRequest(http.MethodPost, "/user/login?token=secret-query", strings.NewReader(`{"password":"hunter2"}`))
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()

	handler(rec, req)

	out := buf.String()
	for _, secret := range []string{"secret-query", "hunter2", `"password"`} {
		if strings.Contains(out, secret) {
			t.Fatalf("access log leaked %q:\n%s", secret, out)
		}
	}

	for _, want := range []string{"[HTTP] 201", "POST /user/login", "127.0.0.1:12345"} {
		if !strings.Contains(out, want) {
			t.Fatalf("access log missing %q:\n%s", want, out)
		}
	}
}

func TestMiddlewareSlowCallAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	old := logx.Reset()
	defer func() {
		if old != nil {
			logx.SetWriter(old)
		}
	}()
	logx.SetWriter(logx.NewWriter(&buf))

	handler := requestid.Middleware()(Middleware(time.Nanosecond)(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Millisecond)
	}))

	req := httptest.NewRequest(http.MethodGet, "/slow", nil)
	req.Header.Set(requestid.Header, "req-test-1")
	rec := httptest.NewRecorder()

	handler(rec, req)

	out := buf.String()
	for _, want := range []string{"slowcall", "req-test-1", "GET /slow"} {
		if !strings.Contains(out, want) {
			t.Fatalf("slow access log missing %q:\n%s", want, out)
		}
	}
	if got := rec.Header().Get(requestid.Header); got != "req-test-1" {
		t.Fatalf("response request id = %q, want req-test-1", got)
	}
}

func TestStatusWriter(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: rec, status: http.StatusOK}

	sw.WriteHeader(http.StatusTeapot)
	sw.WriteHeader(http.StatusInternalServerError)
	if sw.status != http.StatusTeapot {
		t.Fatalf("status = %d, want %d", sw.status, http.StatusTeapot)
	}
	if rec.Code != http.StatusTeapot {
		t.Fatalf("recorder status = %d, want %d", rec.Code, http.StatusTeapot)
	}
}

func TestStatusWriterDefaultsToOK(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: rec, status: http.StatusOK}

	_, _ = sw.Write([]byte("ok"))
	if sw.status != http.StatusOK || rec.Code != http.StatusOK {
		t.Fatalf("status = %d, recorder = %d, want 200", sw.status, rec.Code)
	}
}
