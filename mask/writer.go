package mask

import (
	"encoding/json"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
)

func InstallWriter() error {
	w := logx.Reset()
	if w == nil {
		return fmt.Errorf("maskx: logx writer is not initialized")
	}

	if _, ok := w.(*redactingWriter); ok {
		logx.SetWriter(w)
		return nil
	}

	logx.SetWriter(&redactingWriter{inner: w})

	return nil
}

func MustInstallWriter() {
	if err := InstallWriter(); err != nil {
		logx.Must(err)
	}
}

type redactingWriter struct {
	inner logx.Writer
}

func (w *redactingWriter) Alert(v any) {
	w.inner.Alert(sanitize(v))
}

func (w *redactingWriter) Close() error {
	return w.inner.Close()
}

func (w *redactingWriter) Debug(v any, fields ...logx.LogField) {
	w.inner.Debug(sanitize(v), sanitizeFields(fields)...)
}

func (w *redactingWriter) Error(v any, fields ...logx.LogField) {
	w.inner.Error(sanitize(v), sanitizeFields(fields)...)
}

func (w *redactingWriter) Info(v any, fields ...logx.LogField) {
	w.inner.Info(sanitize(v), sanitizeFields(fields)...)
}

func (w *redactingWriter) Severe(v any) {
	w.inner.Severe(sanitize(v))
}

func (w *redactingWriter) Slow(v any, fields ...logx.LogField) {
	w.inner.Slow(sanitize(v), sanitizeFields(fields)...)
}

func (w *redactingWriter) Stack(v any) {
	w.inner.Stack(sanitize(v))
}

func (w *redactingWriter) Stat(v any, fields ...logx.LogField) {
	w.inner.Stat(sanitize(v), sanitizeFields(fields)...)
}

func sanitizeFields(fields []logx.LogField) []logx.LogField {
	if len(fields) == 0 {
		return fields
	}

	out := make([]logx.LogField, len(fields))
	for i, field := range fields {
		out[i] = logx.LogField{Key: field.Key, Value: sanitize(field.Value)}
	}

	return out
}

func sanitize(v any) any {
	if v == nil {
		return nil
	}

	if s, ok := v.(logx.Sensitive); ok {
		v = s.MaskSensitive()
	}

	switch val := v.(type) {
	case string:
		return Redact(val)
	case []byte:
		return Redact(string(val))
	case error:
		return Redact(val.Error())
	case map[string]any:
		return redactTree(val)
	case []any:
		return redactTree(val)
	case bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return val
	case fmt.Stringer:
		return Redact(val.String())
	}

	b, err := json.Marshal(v)
	if err != nil {
		return Redact(fmt.Sprintf("%+v", v))
	}

	var tree any
	if err := json.Unmarshal(b, &tree); err != nil {
		return Redact(string(b))
	}

	return redactTree(tree)
}

func redactTree(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for key, item := range val {
			if isSensitiveKey(key) {
				out[key] = maskValue(key, item)
				continue
			}

			out[key] = redactTree(item)
		}

		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = redactTree(item)
		}

		return out
	case string:
		return Redact(val)
	default:
		return sanitize(val)
	}
}

func maskValue(key string, v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case string:
		return maskForKey(key, val)
	case []any:
		masked := make([]any, len(val))
		for i, item := range val {
			masked[i] = maskValue(key, item)
		}
		return masked
	case map[string]any:
		return mask
	default:
		return mask
	}
}
