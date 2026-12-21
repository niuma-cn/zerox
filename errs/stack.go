package errs

import (
	"errors"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
)

func WithStack(err error) error {
	if err == nil {
		return nil
	}

	pcs := make([]uintptr, maxStackFrames)
	n := runtime.Callers(2, pcs)

	return &stackError{err: err, stack: formatStack(pcs[:n])}
}

const maxStackFrames = 32

func formatStack(pcs []uintptr) []byte {
	var sb strings.Builder
	frames := runtime.CallersFrames(pcs)
	for {
		frame, more := frames.Next()
		if frame.File != "" && !strings.HasPrefix(frame.Function, "runtime.") {
			sb.WriteString(shortPath(frame.File))
			sb.WriteByte(':')
			sb.WriteString(strconv.Itoa(frame.Line))
			sb.WriteByte('\n')
		}
		if !more {
			break
		}
	}
	if sb.Len() == 0 {
		return nil
	}

	return []byte(sb.String())
}

func shortPath(file string) string {
	if i := strings.Index(file, "/pkg/mod/"); i >= 0 {
		return file[i+len("/pkg/mod/"):]
	}
	if p := mainModulePrefix(); p != "" {
		if i := strings.Index(file, p); i >= 0 {
			return file[i:]
		}
	}
	if i := strings.Index(file, "/src/"); i >= 0 {
		return file[i+len("/src/"):]
	}

	return file
}

func mainModulePrefix() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Path == "" {
		return ""
	}

	return strings.TrimSuffix(info.Main.Path, "/") + "/"
}

func StackOf(err error) []byte {
	var e *stackError
	if errors.As(err, &e) {
		return e.stack
	}

	return nil
}

type stackError struct {
	err   error
	stack []byte
}

func (e *stackError) Error() string { return e.err.Error() }

func (e *stackError) Unwrap() error { return e.err }
