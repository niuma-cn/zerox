package idgen

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
)

var ErrInvalid = errors.New("invalid id")

func Parse(s string) (int, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalid, s)
	}

	return int(id), nil
}

func ParseUint(s string) (uint64, error) {
	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalid, s)
	}

	return id, nil
}

func ParseInt64(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalid, s)
	}

	return id, nil
}

func FormatInt64(id int64) string {
	return strconv.FormatInt(id, 10)
}

func Format(id int) string {
	return strconv.Itoa(id)
}

func FormatUint(id uint64) string {
	return strconv.FormatUint(id, 10)
}

func NewUUID() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}

	return id
}
