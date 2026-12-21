package validator

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/niuma-cn/zerox/errs"
)

type Validator struct {
	validate     *validator.Validate
	invalidParam error
}

func New(invalidParam error) Validator {
	return Validator{
		validate:     validator.New(),
		invalidParam: invalidParam,
	}
}

func (v Validator) Validate(_ *http.Request, data any) error {
	if err := v.validate.Struct(data); err != nil {
		if fieldErrors, ok := err.(validator.ValidationErrors); ok {
			return errs.WithDetails(v.invalidParam, errs.Details{
				FieldViolations: violations(data, fieldErrors),
			})
		}

		return v.invalidParam
	}

	return nil
}

func violations(data any, fieldErrs validator.ValidationErrors) []errs.FieldViolation {
	typ := reflect.TypeOf(data)
	for typ != nil && typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	out := make([]errs.FieldViolation, 0, len(fieldErrs))
	for _, fieldError := range fieldErrs {
		out = append(out, errs.FieldViolation{
			Field:  jsonFieldName(typ, fieldError),
			Reason: strings.ToUpper(fieldError.Tag()),
			Param:  fieldError.Param(),
		})
	}

	return out
}

func jsonFieldName(typ reflect.Type, fieldError validator.FieldError) string {
	if typ != nil && typ.Kind() == reflect.Struct {
		if field, ok := typ.FieldByName(fieldError.StructField()); ok {
			name := strings.Split(field.Tag.Get("json"), ",")[0]
			if name != "" && name != "-" {
				return name
			}
		}
	}

	return fieldError.Field()
}
