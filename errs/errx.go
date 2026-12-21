package errs

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/core/logc"
	"google.golang.org/grpc/status"

	"github.com/niuma-cn/zerox/mask"
	"github.com/niuma-cn/zerox/response"
)

const ModuleSystem = 99

const (
	seqSystemInternal        = 1
	seqSystemInvalidParam    = 2
	seqSystemUnauthorized    = 3
	seqSystemForbidden       = 4
	seqSystemNotFound        = 5
	seqSystemTooManyRequests = 6
)

func Code(project, module, seq int) int {
	return project*10000 + module*100 + seq
}

type Error struct {
	Code   int    `json:"code"`
	Msg    string `json:"msg"`
	Status int    `json:"-"`
}

func (e *Error) Error() string { return e.Msg }

func InvalidArgument(code int, msg string) *Error {
	return NewWithStatus(http.StatusBadRequest, code, msg)
}

func Unauthenticated(code int, msg string) *Error {
	return NewWithStatus(http.StatusUnauthorized, code, msg)
}

func Forbidden(code int, msg string) *Error {
	return NewWithStatus(http.StatusForbidden, code, msg)
}

func NotFound(code int, msg string) *Error {
	return NewWithStatus(http.StatusNotFound, code, msg)
}

func Conflict(code int, msg string) *Error {
	return NewWithStatus(http.StatusConflict, code, msg)
}

func TooManyRequests(code int, msg string) *Error {
	return NewWithStatus(http.StatusTooManyRequests, code, msg)
}

func Internal(code int, msg string) *Error {
	return NewWithStatus(http.StatusInternalServerError, code, msg)
}

func NewWithStatus(status, code int, msg string) *Error {
	return &Error{Code: code, Msg: msg, Status: status}
}

type SystemErrors struct {
	Internal        *Error
	InvalidParam    *Error
	Unauthorized    *Error
	Forbidden       *Error
	NotFound        *Error
	TooManyRequests *Error
}

func System(project int) SystemErrors {
	return SystemErrors{
		Internal:        Internal(Code(project, ModuleSystem, seqSystemInternal), "系统内部错误"),
		InvalidParam:    InvalidArgument(Code(project, ModuleSystem, seqSystemInvalidParam), "请求参数错误"),
		Unauthorized:    Unauthenticated(Code(project, ModuleSystem, seqSystemUnauthorized), "未登录或登录已过期"),
		Forbidden:       Forbidden(Code(project, ModuleSystem, seqSystemForbidden), "无权限访问"),
		NotFound:        NotFound(Code(project, ModuleSystem, seqSystemNotFound), "资源不存在"),
		TooManyRequests: TooManyRequests(Code(project, ModuleSystem, seqSystemTooManyRequests), "请求过于频繁，请稍后再试"),
	}
}

func (e *Error) HTTPStatus() int {
	if e.Status >= 400 && e.Status <= 599 {
		return e.Status
	}

	return http.StatusInternalServerError
}

var paramErrorHints = []string{
	" is not set",
	" is not fully set",
	"type mismatch for field",
	"is not defined in options",
	"invalid character",
	"unexpected end of JSON input",
	"cannot unmarshal",
}

func IsParamError(err error) bool {
	if err == nil {
		return false
	}

	msg := err.Error()
	for _, hint := range paramErrorHints {
		if strings.Contains(msg, hint) {
			return true
		}
	}

	return false
}

type Translator interface {
	TransCode(ctx context.Context, code int, fallback string) string
}

var translator Translator

func SetTranslator(t Translator) {
	translator = t
}

func Message(ctx context.Context, code int, fallback string) string {
	if translator == nil {
		return fallback
	}

	return translator.TransCode(ctx, code, fallback)
}

func withDetails(err error, body response.Body) response.Body {
	if details, ok := DetailsOf(err); ok {
		body.Details = details
	}

	return body
}

func HandlerFor(project int) func(ctx context.Context, err error) (int, any) {
	sys := System(project)

	return func(ctx context.Context, err error) (int, any) {
		var e *Error
		if errors.As(err, &e) {
			if e.HTTPStatus() >= http.StatusInternalServerError {
				logc.Errorf(ctx, "errx: %s (code=%d)", mask.Redact(e.Error()), e.Code)
			}
			return e.HTTPStatus(), withDetails(err, response.Body{Code: e.Code, Msg: Message(ctx, e.Code, e.Msg)})
		}

		if IsParamError(err) {
			return sys.InvalidParam.Status, withDetails(err, response.Body{
				Code: sys.InvalidParam.Code,
				Msg:  Message(ctx, sys.InvalidParam.Code, sys.InvalidParam.Msg),
			})
		}

		if _, ok := status.FromError(err); ok {
			logc.Debugf(ctx, "errx: rpc call failed: %s", mask.Redact(err.Error()))
			return http.StatusInternalServerError, response.Body{
				Code: sys.Internal.Code,
				Msg:  Message(ctx, sys.Internal.Code, sys.Internal.Msg),
			}
		}

		logc.Errorf(ctx, "errx: unhandled error: %s", mask.Redact(err.Error()))
		return http.StatusInternalServerError, response.Body{
			Code: sys.Internal.Code,
			Msg:  Message(ctx, sys.Internal.Code, sys.Internal.Msg),
		}
	}
}
