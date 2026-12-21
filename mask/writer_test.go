package mask

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/core/logx"
)

func TestRedactingWriter(t *testing.T) {
	var buf bytes.Buffer
	old := logx.Reset()
	defer func() {
		if old != nil {
			logx.SetWriter(old)
		}
	}()

	logx.SetWriter(&redactingWriter{inner: logx.NewWriter(&buf)})

	logx.Infof("login password=%s token=%s", "hunter2", "abc.def.ghi")
	fields := map[string]any{
		"username": "admin",
		"password": "hunter2",
		"email":    "alice@example.com",
		"mobile":   "13800138000",
	}
	logx.Infov(fields)
	if fields["password"] != "hunter2" {
		t.Fatal("logging should not mutate the caller's map")
	}
	logx.Infov(map[string]any{
		"user": struct {
			Name     string `json:"name"`
			Password string `json:"password"`
		}{Name: "alice", Password: "nested-secret"},
	})
	logx.Errorf("startup failed: %v", errors.New("dial mysql://root:123456@tcp(127.0.0.1:3306)/db failed"))

	out := buf.String()
	for _, secret := range []string{"hunter2", "abc.def.ghi", "alice@example.com", "13800138000", "123456", "nested-secret"} {
		if strings.Contains(out, secret) {
			t.Fatalf("log leaked %q:\n%s", secret, out)
		}
	}

	for _, masked := range []string{"***", "a***@example.com", "138****8000", "root:***@tcp"} {
		if !strings.Contains(out, masked) {
			t.Fatalf("log missing masked value %q:\n%s", masked, out)
		}
	}
}
