// Package callsite provides helpers for capturing call-site context
// (file name, line number, and function name) and prefixing it onto
// formatted strings and errors.
//
// It is useful for producing log and error messages that automatically
// identify where in the source they were generated, without having to
// hand-write that information at each call site.
package callsite

import (
	"errors"
	"fmt"
	"path"
	"runtime"
)

// SprintfContext formats according to a format specifier and returns the
// resulting string, prefixed with the call-site context of the caller.
//
// The prefix has the form "file.go:42:pkg.Func()::".
func SprintfContext(format string, a ...interface{}) string {
	// Pass 1 to account for the indirection through SprintfContext itself.
	return fmt.Sprintf(getContextOfCaller(1)+format, a...)
}

// ErrorfContext formats according to a format specifier and returns an
// error whose message is prefixed with the call-site context of the caller.
//
// The prefix has the form "file.go:42:pkg.Func()::".
func ErrorfContext(format string, a ...interface{}) error {
	// Pass 1 to account for the indirection through SprintfContext itself.
	return errors.New(fmt.Sprintf(getContextOfCaller(1)+format, a...))
}

// getContextOfCaller returns the call-site context of the function that
// called the exported helper invoking it.
//
// additionalCallDepth is the number of stack frames between getContextOfCaller
// and the original caller beyond the original caller's own frame; in practice
// each exported helper passes 1 to account for its own frame.
func getContextOfCaller(additionalCallDepth int) string {
	// 1 frame for the original caller, plus any extra indirection.
	callDepth := 1 + additionalCallDepth
	pc, file, line, ok := runtime.Caller(callDepth)
	if !ok {
		return "unknown"
	}
	funcName := runtime.FuncForPC(pc).Name()
	fileName := path.Base(file) // Extract the file name from the full path
	return fmt.Sprintf("%s:%d:%s()::", fileName, line, funcName)
}

// CurrentFunctionName returns the fully-qualified name of the function that
// called it, suffixed with "()". It returns "unknown" if the caller cannot
// be determined.
func CurrentFunctionName() string {
	// 1 to get the caller of this function
	pc, _, _, ok := runtime.Caller(1)
	if !ok {
		return "unknown"
	}
	return runtime.FuncForPC(pc).Name() + "()"
}
