package errs

import (
	"fmt"
	"runtime"
)

// WrapError is a simple error with just a message
type WrapError struct {
	Msg string `json:"msg"`
}

// StackError is an error with underlying error and message
type StackError struct {
	Err error `json:"error"`
	Msg string `json:"msg"`
}

func (err WrapError) Error() string {
	return err.Msg
}

func (err StackError) Error() string {
	return err.Err.Error()
}

// ErrorToString converts an error to a safe client-facing string
func ErrorToString(err interface{}) string {
	switch v := err.(type) {
	case StackError:
		// 符合预期的错误，可以直接返回给客户端
		return v.Err.Error()
	case WrapError:
		// 符合预期的错误，可以直接返回给客户端
		return v.Msg
	case error:
		// judge the type of err
		// if it is a runtime error, return a generic message
		if _, ok := err.(runtime.Error); ok {
			return fmt.Sprintf("服务器发生错误,请联系管理员:%s", err.(error).Error())
		}
		return err.(error).Error()
	default:
		// 一律返回服务器错误，避免返回堆栈错误给客户端，实际还可以针对系统错误做其他处理
		return "服务器发生错误"
	}
}
