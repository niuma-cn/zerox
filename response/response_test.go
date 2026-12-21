package response

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func TestOkHandler(t *testing.T) {
	out, ok := OkHandler(context.Background(), map[string]int{"id": 1}).(Body)
	if !ok {
		t.Fatalf("OkHandler() type = %T, want Body", out)
	}
	if out.Code != SuccessCode || out.Msg != SuccessMsg || out.Data == nil {
		t.Fatalf("OkHandler() = %+v", out)
	}
}

func TestOkCtxDoesNotDoubleWrap(t *testing.T) {
	w := httptest.NewRecorder()
	OkCtx(context.Background(), w, map[string]int{"id": 1})
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Body.String(); got != `{"code":0,"msg":"success","data":{"id":1}}` {
		t.Fatalf("body = %s", got)
	}
}

func TestOkHandlerRegisteredWithHttpx(t *testing.T) {
	httpx.SetOkHandler(OkHandler)
	t.Cleanup(func() { httpx.SetOkHandler(nil) })

	w := httptest.NewRecorder()
	httpx.OkJsonCtx(context.Background(), w, map[string]int{"id": 1})
	if got := w.Body.String(); got != `{"code":0,"msg":"success","data":{"id":1}}` {
		t.Fatalf("body = %s", got)
	}
}
