package mask

import (
	"errors"
	"regexp"
	"strings"
)

const mask = "***"

const EchoMask = "***"

func Secret(s string) string {
	if s == "" {
		return ""
	}

	return EchoMask
}

func Token(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return EchoMask
	}

	return s[:8] + EchoMask + s[len(s)-8:]
}

func Phone(s string) string {
	if s == "" {
		return ""
	}

	r := []rune(s)
	if len(r) <= 7 {
		return mask
	}

	return string(r[:3]) + strings.Repeat("*", len(r)-7) + string(r[len(r)-4:])
}

func Email(s string) string {
	if s == "" {
		return ""
	}

	at := strings.LastIndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return mask
	}

	return string([]rune(s[:at])[:1]) + mask + s[at:]
}

func IDCard(s string) string {
	if s == "" {
		return ""
	}

	r := []rune(s)
	if len(r) < 11 {
		return mask
	}

	return string(r[:6]) + strings.Repeat("*", len(r)-10) + string(r[len(r)-4:])
}

func Error(err error) error {
	if err == nil {
		return nil
	}

	msg := Redact(err.Error())
	if msg == err.Error() {
		return err
	}

	return errors.New(msg)
}

var (
	sensitiveKeys = map[string]struct{}{
		"password":      {},
		"passwd":        {},
		"pwd":           {},
		"secret":        {},
		"token":         {},
		"accesstoken":   {},
		"refreshtoken":  {},
		"idtoken":       {},
		"authorization": {},
		"apikey":        {},
		"clientsecret":  {},
		"privatekey":    {},
		"accesssecret":  {},
		"jwt":           {},
		"captcha":       {},
		"mobile":        {},
		"phone":         {},
		"email":         {},
		"idcard":        {},
		"idnumber":      {},
		"bankcard":      {},
	}

	sensitiveKeyPattern = `password|passwd|pwd|secret|token|access_token|accessToken|refresh_token|refreshToken|id_token|idToken|` +
		`authorization|api_key|apiKey|apikey|client_secret|clientSecret|private_key|privateKey|access_secret|accessSecret|jwt|captcha|` +
		`mobile|phone|email|id_card|idCard|id_number|idNumber|bank_card|bankCard`

	jsonKVRe = regexp.MustCompile(`(?i)("(` + sensitiveKeyPattern + `)"\s*:\s*")((?:\\.|[^"\\])*)(")`)

	plainKVRe = regexp.MustCompile(`(?i)\b(` + sensitiveKeyPattern + `)=([^\s&,;"']+)`)

	textKVRe = regexp.MustCompile(`(?i)\b(` + sensitiveKeyPattern + `)\s*:\s*"((?:\\.|[^"\\])*)"`)

	authHeaderRe = regexp.MustCompile(`(?im)(authorization\s*:\s*)([^\r\n]+)`)

	bearerRe = regexp.MustCompile(`(?i)\b(bearer\s+)[a-z0-9._~+/=-]+`)

	jwtRe = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}`)

	urlUserInfoRe = regexp.MustCompile(`([a-z][a-z0-9+.-]*://[^/\s:@]+):([^@\s/]+)@`)

	dsnRe = regexp.MustCompile(`(^|[\s,(=])([A-Za-z0-9_.-]+):([^@\s/][^@\s]*)@(tcp|unix)\(`)
)

func Redact(s string) string {
	if s == "" {
		return s
	}

	s = jsonKVRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := jsonKVRe.FindStringSubmatch(m)
		if len(sub) != 5 {
			return m
		}

		return sub[1] + maskForKey(sub[2], sub[3]) + sub[4]
	})
	s = plainKVRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := plainKVRe.FindStringSubmatch(m)
		if len(sub) != 3 {
			return m
		}

		return sub[1] + "=" + maskForKey(sub[1], sub[2])
	})
	s = textKVRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := textKVRe.FindStringSubmatch(m)
		if len(sub) != 3 {
			return m
		}

		return sub[1] + `:"` + maskForKey(sub[1], sub[2]) + `"`
	})
	s = authHeaderRe.ReplaceAllString(s, `${1}`+mask)
	s = bearerRe.ReplaceAllString(s, `${1}`+mask)
	s = jwtRe.ReplaceAllString(s, mask)
	s = urlUserInfoRe.ReplaceAllString(s, `${1}:`+mask+`@`)
	s = dsnRe.ReplaceAllString(s, `${1}${2}:`+mask+`@${4}(`)

	return s
}

func normalizeKey(key string) string {
	key = strings.ToLower(strings.TrimSpace(key))
	key = strings.ReplaceAll(key, "_", "")
	key = strings.ReplaceAll(key, "-", "")

	return key
}

func isSensitiveKey(key string) bool {
	_, ok := sensitiveKeys[normalizeKey(key)]

	return ok
}

func maskForKey(key, value string) string {
	if value == "" {
		return value
	}

	switch normalizeKey(key) {
	case "mobile", "phone":
		return Phone(value)
	case "email":
		return Email(value)
	case "idcard", "idnumber", "bankcard":
		return IDCard(value)
	default:
		return Secret(value)
	}
}
