package errs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/niuma-cn/zerox/response"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	testProjectCore    = 10
	testProjectFile    = 11
	testProjectMessage = 12
	testProjectMember  = 14
)

func TestCode(t *testing.T) {
	cases := []struct {
		project int
		module  int
		seq     int
		want    int
	}{
		{testProjectCore, 1, 1, 100101},
		{testProjectCore, ModuleSystem, 1, 109901},
		{testProjectFile, 1, 1, 110101},
		{testProjectMessage, ModuleSystem, 3, 129903},
		{testProjectMember, ModuleSystem, 1, 149901},
	}
	for _, c := range cases {
		if got := Code(c.project, c.module, c.seq); got != c.want {
			t.Errorf("Code(%d,%d,%d) = %d, want %d", c.project, c.module, c.seq, got, c.want)
		}
	}
}

func TestSystemIsolatedByProject(t *testing.T) {
	if got := System(testProjectCore).Internal.Code; got != 109901 {
		t.Errorf("core internal code = %d, want 109901", got)
	}
	if got := System(testProjectFile).Internal.Code; got != 119901 {
		t.Errorf("file internal code = %d, want 119901", got)
	}
}

func TestHTTPStatus(t *testing.T) {
	cases := []struct {
		name string
		err  *Error
		want int
	}{
		{"类别构造函数的状态直接生效", Conflict(100101, "版本冲突"), http.StatusConflict},
		{"零值状态按 500", &Error{Code: 100101, Msg: "x"}, http.StatusInternalServerError},
		{"显式 200 按 500", &Error{Code: 100101, Msg: "x", Status: http.StatusOK}, http.StatusInternalServerError},
		{"3xx 按 500", &Error{Code: 100101, Msg: "x", Status: http.StatusTemporaryRedirect}, http.StatusInternalServerError},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.err.HTTPStatus(); got != c.want {
				t.Errorf("HTTPStatus() = %d, want %d", got, c.want)
			}
		})
	}
}

func TestHandlerFor(t *testing.T) {
	cases := []struct {
		name       string
		project    int
		err        error
		wantStatus int
		wantCode   int
		wantMsg    string
	}{
		{
			name:       "业务错误用定义处的状态码并保留 msg",
			project:    testProjectCore,
			err:        InvalidArgument(Code(testProjectCore, 1, 1), "用户名或密码错误"),
			wantStatus: http.StatusBadRequest,
			wantCode:   100101,
			wantMsg:    "用户名或密码错误",
		},
		{
			name:       "未登录应为 401",
			project:    testProjectCore,
			err:        System(testProjectCore).Unauthorized,
			wantStatus: http.StatusUnauthorized,
			wantCode:   109903,
			wantMsg:    "未登录或登录已过期",
		},
		{
			name:       "包装后的错误仍可识别",
			project:    testProjectCore,
			err:        fmt.Errorf("find user: %w", System(testProjectCore).NotFound),
			wantStatus: http.StatusNotFound,
			wantCode:   109905,
			wantMsg:    "资源不存在",
		},
		{
			name:       "参数解析错误应为 400（客户端输入问题）",
			project:    testProjectCore,
			err:        errors.New(`field "version" is not set`),
			wantStatus: http.StatusBadRequest,
			wantCode:   109902,
			wantMsg:    "请求参数错误",
		},
		{
			name:       "未知错误用本项目的兜底码且不泄漏细节",
			project:    testProjectCore,
			err:        errors.New("db exploded: password=123456"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   109901,
			wantMsg:    "系统内部错误",
		},
		{
			name:       "文件服务的兜底码不串到 core",
			project:    testProjectFile,
			err:        errors.New("disk full"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   119901,
			wantMsg:    "系统内部错误",
		},
		{
			name:       "状态码非法的错误也落 500",
			project:    testProjectCore,
			err:        &Error{Code: 100101, Msg: "定义处漏了状态"},
			wantStatus: http.StatusInternalServerError,
			wantCode:   100101,
			wantMsg:    "定义处漏了状态",
		},
		{
			name:       "rpc 调用失败仍落 500 且不泄漏上游细节",
			project:    testProjectCore,
			err:        status.Error(codes.Unavailable, "dial tcp 127.0.0.1:9200: connect: connection refused"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   109901,
			wantMsg:    "系统内部错误",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, body := HandlerFor(c.project)(context.Background(), c.err)
			if status != c.wantStatus {
				t.Fatalf("status = %d, want %d", status, c.wantStatus)
			}
			b, ok := body.(response.Body)
			if !ok {
				t.Fatalf("body type = %T, want response.Body", body)
			}
			if b.Code != c.wantCode {
				t.Errorf("body.code = %d, want %d", b.Code, c.wantCode)
			}
			if b.Msg != c.wantMsg {
				t.Errorf("body.msg = %q, want %q", b.Msg, c.wantMsg)
			}
		})
	}
}
