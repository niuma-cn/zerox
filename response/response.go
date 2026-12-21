package response

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

const SuccessCode = 0

const SuccessMsg = "success"

type Body struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	Data    any    `json:"data,omitempty"`
	Details any    `json:"details,omitempty"`
}

func OkCtx(ctx context.Context, w http.ResponseWriter, data any) {
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, Body{Code: SuccessCode, Msg: SuccessMsg, Data: data})
}

func OkHandler(_ context.Context, data any) any {
	return Body{Code: SuccessCode, Msg: SuccessMsg, Data: data}
}
