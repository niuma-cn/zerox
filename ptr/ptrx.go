package ptr

import "time"

var zeroTime time.Time

func DerefStr(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func NilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func GetPointer[T comparable](value T) *T {
	return &value
}

func GetSlicePointer[T comparable](value []T) []*T {
	result := make([]*T, 0, len(value))
	for _, v := range value {
		result = append(result, GetPointer(v))
	}

	return result
}

func GetStatusPointer(value *uint32) *uint8 {
	if value == nil {
		return nil
	}

	result := uint8(*value)
	return &result
}

func GetTimePointer(value *int64, nsec int64) *time.Time {
	if value == nil {
		return nil
	}

	result := time.Unix(*value, nsec)
	return &result
}

func GetTimeMilliPointer(value *int64) *time.Time {
	if value == nil {
		return nil
	}

	result := time.UnixMilli(*value)
	return &result
}

func GetUnixMilliPointer(value int64) *int64 {
	if value == zeroTime.UnixMilli() {
		return nil
	}

	return &value
}
