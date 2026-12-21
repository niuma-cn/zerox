package i18n

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestTransCode(t *testing.T) {
	tr := MustNewTranslator(Conf{}, os.DirFS("testdata"))

	if got := tr.TransCode(context.Background(), 109901, "fallback"); got != "系统内部错误" {
		t.Fatalf("默认语言应回退中文，got %q", got)
	}

	enCtx := WithLang(context.Background(), "en")
	if got := tr.TransCode(enCtx, 109901, "fallback"); got != "internal server error" {
		t.Fatalf("英文翻译不符合预期，got %q", got)
	}

	zhCNCtx := WithLang(context.Background(), "zh-CN")
	if got := tr.TransCode(zhCNCtx, 100101, "fallback"); got != "用户名或密码错误" {
		t.Fatalf("zh-CN 应匹配 zh，got %q", got)
	}

	if got := tr.TransCode(enCtx, 999999, "fallback"); got != "fallback" {
		t.Fatalf("缺失词条应回退 fallback，got %q", got)
	}
}

func TestTrans(t *testing.T) {
	tr := MustNewTranslator(Conf{}, os.DirFS("testdata"))

	if got := tr.Trans(context.Background(), "common.success"); got != "成功" {
		t.Fatalf("common.success 中文翻译不符合预期，got %q", got)
	}
	if got := tr.Trans(WithLang(context.Background(), "en"), "common.deleteSuccess"); got != "deleted successfully" {
		t.Fatalf("common.deleteSuccess 英文翻译不符合预期，got %q", got)
	}
	if got := tr.Trans(context.Background(), "not.exist"); got != "not.exist" {
		t.Fatalf("缺失消息应原样返回，got %q", got)
	}
}

func TestMiddleware(t *testing.T) {
	var got string
	handler := Middleware(func(_ http.ResponseWriter, r *http.Request) {
		got = LangFromContext(r.Context())
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(Header, "en-US")
	handler(httptest.NewRecorder(), req)

	if got != "en-US" {
		t.Fatalf("中间件未写入语言，got %q", got)
	}
}

func TestLangFromContextDefault(t *testing.T) {
	if got := LangFromContext(context.Background()); got != DefaultLang {
		t.Fatalf("缺失语言应回退 %q，got %q", DefaultLang, got)
	}
}
