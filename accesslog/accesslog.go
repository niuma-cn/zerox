package accesslog

import (
	"bufio"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const DefaultSlowThreshold = 500 * time.Millisecond

func Middleware(slowThreshold time.Duration) rest.Middleware {
	if slowThreshold <= 0 {
		slowThreshold = DefaultSlowThreshold
	}

	return rest.ToMiddleware(func(next http.Handler) http.Handler {
		return handler(next, slowThreshold)
	})
}

func handler(next http.Handler, slowThreshold time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(sw, r)

		duration := time.Since(start)
		logger := logx.WithContext(r.Context()).WithDuration(duration)
		line := "[HTTP] %d - %s %s - %s"
		args := []any{sw.status, r.Method, r.URL.Path, httpx.GetRemoteAddr(r)}

		if duration > slowThreshold {
			logger.Slowf(line+" - slowcall", args...)
			return
		}

		logger.Infof(line, args...)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	written bool
}

func (w *statusWriter) WriteHeader(code int) {
	if w.written {
		return
	}

	w.status = code
	w.written = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}

	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("accesslog: response writer does not implement http.Hijacker")
	}

	return hijacker.Hijack()
}

func (w *statusWriter) Push(target string, opts *http.PushOptions) error {
	pusher, ok := w.ResponseWriter.(http.Pusher)
	if !ok {
		return http.ErrNotSupported
	}

	return pusher.Push(target, opts)
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
