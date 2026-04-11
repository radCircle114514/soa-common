package errs

import (
	"runtime"
)

// ErrorKind describes high-level categories used by handlers and middleware.
type ErrorKind string

const (
	KindBusiness   ErrorKind = "business"
	KindValidation ErrorKind = "validation"
	KindAuth       ErrorKind = "auth"
	KindPermission ErrorKind = "permission"
	KindNotFound   ErrorKind = "not_found"
	KindConflict   ErrorKind = "conflict"
	KindDependency ErrorKind = "dependency"
	KindInternal   ErrorKind = "internal"
)

// Default business error codes; callers can define service-level codes as needed.
const (
	CodeUnknown       = 10000
	CodeValidation    = 10001
	CodeAuth          = 10002
	CodePermission    = 10003
	CodeNotFound      = 10004
	CodeConflict      = 10005
	CodeDependency    = 10006
	CodeInternal      = 10007
	CodeBusinessStart = 11000
)

// AppError carries safe client-facing fields and keeps root cause for logs.
type AppError struct {
	Kind      ErrorKind `json:"kind"`
	Code      int       `json:"code"`
	PublicMsg string    `json:"msg"`
	Err       error     `json:"error,omitempty"`
	Op        string    `json:"op,omitempty"`
	Retryable bool      `json:"retryable,omitempty"`
}

func (err AppError) Error() string {
	if err.Err != nil {
		return err.Err.Error()
	}
	if err.PublicMsg != "" {
		return err.PublicMsg
	}
	return "unknown error"
}

func (err AppError) Unwrap() error {
	return err.Err
}

// ClientMessage returns a safe text for API responses.
func (err AppError) ClientMessage() string {
	if err.PublicMsg != "" {
		return err.PublicMsg
	}

	switch err.Kind {
	case KindValidation:
		return "请求参数错误"
	case KindAuth:
		return "认证失败"
	case KindPermission:
		return "无权限访问"
	case KindNotFound:
		return "资源未找到"
	case KindConflict:
		return "资源状态冲突"
	case KindDependency:
		return "依赖服务异常"
	case KindBusiness:
		return "业务处理失败"
	default:
		return "服务器发生错误"
	}
}

// IsExpected reports if error is expected and can return business-level failure code.
func (err AppError) IsExpected() bool {
	switch err.Kind {
	case KindBusiness, KindValidation, KindAuth, KindPermission, KindNotFound, KindConflict:
		return true
	default:
		return false
	}
}

// ClientCode returns default code when caller did not set one.
func (err AppError) ClientCode() int {
	if err.Code > 0 {
		return err.Code
	}

	switch err.Kind {
	case KindValidation:
		return CodeValidation
	case KindAuth:
		return CodeAuth
	case KindPermission:
		return CodePermission
	case KindNotFound:
		return CodeNotFound
	case KindConflict:
		return CodeConflict
	case KindDependency:
		return CodeDependency
	case KindInternal:
		return CodeInternal
	case KindBusiness:
		return CodeBusinessStart
	default:
		return CodeUnknown
	}
}

// NewExpectedError builds a simple, client-visible business error.
func NewExpectedError(msg string) AppError {
	return AppError{Kind: KindBusiness, PublicMsg: msg, Code: CodeBusinessStart}
}

// NewInternalError wraps unknown failures and keeps safe API output.
func NewInternalError(err error, op string) AppError {
	return AppError{Kind: KindInternal, PublicMsg: "服务器发生错误", Err: err, Op: op, Code: CodeInternal}
}

// ErrorToString converts an error to a safe client-facing string
func ErrorToString(err interface{}) string {
	switch v := err.(type) {
	case AppError:
		return v.ClientMessage()
	case *AppError:
		if v == nil {
			return "服务器发生错误"
		}
		return v.ClientMessage()
	case error:
		if _, ok := err.(runtime.Error); ok {
			return "服务器发生错误"
		}
		// Unknown error types are treated as internal to avoid leaking details.
		return "服务器发生错误"
	default:
		// 一律返回服务器错误，避免返回堆栈错误给客户端，实际还可以针对系统错误做其他处理
		return "服务器发生错误"
	}
}

// ErrorToClientCode returns service-level error code for clients.
func ErrorToClientCode(err interface{}) int {
	switch v := err.(type) {
	case AppError:
		return v.ClientCode()
	case *AppError:
		if v == nil {
			return CodeUnknown
		}
		return v.ClientCode()
	default:
		return CodeUnknown
	}
}

// IsExpectedError reports whether an error is expected business failure.
func IsExpectedError(err interface{}) bool {
	switch v := err.(type) {
	case AppError:
		return v.IsExpected()
	case *AppError:
		if v == nil {
			return false
		}
		return v.IsExpected()
	default:
		return false
	}
}
