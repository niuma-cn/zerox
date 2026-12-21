package crypt

import "testing"

func TestHashCheckRoundTrip(t *testing.T) {
	hashed, err := HashPassword("123456")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if hashed == "123456" {
		t.Fatal("哈希不能等于明文")
	}

	if !CheckPassword(hashed, "123456") {
		t.Fatal("正确密码应通过校验")
	}

	if CheckPassword(hashed, "wrong") {
		t.Fatal("错误密码不应通过校验")
	}
}

func TestHashIsSalted(t *testing.T) {
	h1, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	h2, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if h1 == h2 {
		t.Fatal("bcrypt 每次应加盐，同一明文两次哈希结果必须不同")
	}
}

func TestCheckPasswordMalformedHash(t *testing.T) {
	if CheckPassword("not-a-bcrypt-hash", "x") {
		t.Fatal("非法哈希应判定为不通过")
	}
}
