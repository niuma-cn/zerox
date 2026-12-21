package validator_test

import (
	"errors"
	"testing"

	"github.com/niuma-cn/zerox/errs"
	"github.com/niuma-cn/zerox/validator"
)

type sampleReq struct {
	Name string `json:"name" validate:"required"`
	Age  int    `json:"age" validate:"gte=18"`
	Kind string `json:"kind" validate:"oneof=a b"`
}

func TestValidateAttachesFieldViolations(t *testing.T) {
	v := validator.New(errs.InvalidArgument(109902, "请求参数错误"))

	err := v.Validate(nil, &sampleReq{})
	if err == nil {
		t.Fatal("Validate: expected error, got nil")
	}

	var base *errs.Error
	if !errors.As(err, &base) || base.Code != 109902 {
		t.Fatalf("errors.As 丢失原始参数错误: %v", err)
	}

	details, ok := errs.DetailsOf(err)
	if !ok {
		t.Fatal("DetailsOf: 缺少 details")
	}

	want := map[string]string{
		"name": "REQUIRED",
		"age":  "GTE",
		"kind": "ONEOF",
	}
	if len(details.FieldViolations) != len(want) {
		t.Fatalf("FieldViolations = %v, want %d 条", details.FieldViolations, len(want))
	}
	for _, violation := range details.FieldViolations {
		if want[violation.Field] != violation.Reason {
			t.Errorf("字段 %q 的原因 = %q, want %q", violation.Field, violation.Reason, want[violation.Field])
		}
	}
}

func TestValidateOK(t *testing.T) {
	v := validator.New(errs.InvalidArgument(109902, "请求参数错误"))

	if err := v.Validate(nil, &sampleReq{Name: "张三", Age: 20, Kind: "a"}); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}
