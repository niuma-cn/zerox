package errs_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/niuma-cn/zerox/errs"
	"github.com/niuma-cn/zerox/response"
)

const testProjectCore = 10

func TestHandlerForIncludesDetails(t *testing.T) {
	sys := errs.System(testProjectCore)
	detailed := errs.WithDetails(sys.InvalidParam, errs.Details{
		FieldViolations: []errs.FieldViolation{{Field: "startTime", Reason: "REQUIRED"}},
	})

	status, payload := errs.HandlerFor(testProjectCore)(context.Background(), detailed)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", status, http.StatusBadRequest)
	}

	body, ok := payload.(response.Body)
	if !ok {
		t.Fatalf("payload 类型 = %T, want response.Body", payload)
	}
	details, ok := body.Details.(errs.Details)
	if !ok {
		t.Fatalf("details 类型 = %T, want errs.Details", body.Details)
	}
	if len(details.FieldViolations) != 1 || details.FieldViolations[0].Field != "startTime" {
		t.Fatalf("details = %+v", details)
	}

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"details"`, `"fieldViolations"`, `"startTime"`} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("响应 JSON 缺少 %s: %s", key, raw)
		}
	}
}

func TestWithDetailsKeepsErrorChain(t *testing.T) {
	base := errs.NotFound(150101, "客户不存在")
	detailed := errs.WithDetails(base, errs.Details{})

	var got *errs.Error
	if !errors.As(detailed, &got) || got.Code != 150101 {
		t.Fatalf("errors.As 丢失原始错误: %v", detailed)
	}
}
