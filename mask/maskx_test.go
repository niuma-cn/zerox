package mask

import (
	"errors"
	"strings"
	"testing"
)

func TestMaskHelpers(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"secret empty", Secret(""), ""},
		{"secret", Secret("hunter2"), "***"},
		{"phone empty", Phone(""), ""},
		{"phone", Phone("13800138000"), "138****8000"},
		{"phone short", Phone("123"), "***"},
		{"phone 7 digits", Phone("1234567"), "***"},
		{"phone already masked", Phone("138****8000"), "138****8000"},
		{"email empty", Email(""), ""},
		{"email", Email("alice@example.com"), "a***@example.com"},
		{"email short local", Email("a@example.com"), "a***@example.com"},
		{"email invalid", Email("not-an-email"), "***"},
		{"id card", IDCard("110101199001011234"), "110101********1234"},
		{"id card short", IDCard("123456"), "***"},
		{"id card 10 digits", IDCard("1234567890"), "***"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.got != c.want {
				t.Fatalf("got %q, want %q", c.got, c.want)
			}
		})
	}
}

func TestRedact(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "json keys",
			in:   `{"username":"admin","password":"hunter2","token":"abc.def.ghi","mobile":"13800138000","email":"alice@example.com"}`,
			want: `{"username":"admin","password":"***","token":"***","mobile":"138****8000","email":"a***@example.com"}`,
		},
		{
			name: "camel case json keys",
			in:   `{"accessToken":"abc","refreshToken":"def","idCard":"110101199001011234"}`,
			want: `{"accessToken":"***","refreshToken":"***","idCard":"110101********1234"}`,
		},
		{
			name: "non sensitive token keys",
			in:   `token_id=abc&page_token=xyz&next_page_token=123`,
			want: `token_id=abc&page_token=xyz&next_page_token=123`,
		},
		{
			name: "plain key value",
			in:   `password=hunter2&token=abc&email=alice@example.com&mobile=13800138000`,
			want: `password=***&token=***&email=a***@example.com&mobile=138****8000`,
		},
		{
			name: "authorization header",
			in:   "Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJ1c2VySWQiOiIxIn0.signature",
			want: "Authorization: ***",
		},
		{
			name: "bearer without header",
			in:   "call with Bearer eyJhbGciOiJIUzI1NiJ9.eyJ1c2VySWQiOiIxIn0.signature done",
			want: "call with Bearer *** done",
		},
		{
			name: "bare jwt",
			in:   "token=eyJhbGciOiJIUzI1NiJ9.eyJ1c2VySWQiOiIxIn0.signature",
			want: "token=***",
		},
		{
			name: "url userinfo",
			in:   "postgres://user:p%40ss@db.local:5432/app",
			want: "postgres://user:***@db.local:5432/app",
		},
		{
			name: "mysql dsn",
			in:   "open mysql://root:123456@tcp(127.0.0.1:3306)/zero_admin failed",
			want: "open mysql://root:***@tcp(127.0.0.1:3306)/zero_admin failed",
		},
		{
			name: "protobuf text",
			in:   `password:"123456" token:"abc.def.ghi" username:"admin"`,
			want: `password:"***" token:"***" username:"admin"`,
		},
		{
			name: "captcha",
			in:   `captcha=ABCD1&captchaId=abc`,
			want: `captcha=***&captchaId=abc`,
		},
		{
			name: "no sensitive data",
			in:   "GET /user/info 200 in 3ms",
			want: "GET /user/info 200 in 3ms",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Redact(c.in); got != c.want {
				t.Fatalf("Redact() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestError(t *testing.T) {
	orig := errors.New("dial mysql://root:123456@tcp(127.0.0.1:3306)/db failed")
	got := Error(orig)
	if strings.Contains(got.Error(), "123456") {
		t.Fatalf("Error() leaked password: %q", got.Error())
	}
	if !strings.Contains(got.Error(), "root:***@tcp") {
		t.Fatalf("Error() = %q, want masked DSN", got.Error())
	}

	plain := errors.New("connection refused")
	if Error(plain) != plain {
		t.Fatal("Error() should keep unchanged error")
	}
	if Error(nil) != nil {
		t.Fatal("Error(nil) should be nil")
	}
}
