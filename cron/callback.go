package cron

import (
	"reflect"
	"runtime"

	"github.com/iznilul/soa-common/global"
)

// CronProcessor is a cron job function type
type CronProcessor func() error

// CronProcessorWithArgs is a cron job function that accepts arguments
type CronProcessorWithArgs func(args ...interface{}) error

// WarnHandler is called when a cron job fails or panics
type WarnHandler func(jobName string, err interface{})

// warnHandler is the global warn handler for cron notifications
var warnHandler WarnHandler

// SetWarnHandler sets a custom warn handler for cron job failures
// The handler will be called with the job name and the error/panic value
func SetWarnHandler(handler WarnHandler) {
	warnHandler = handler
}

// CronCallbackFunc wraps cron job execution with panic recovery and logging
func CronCallbackFunc(fn CronProcessor, fna CronProcessorWithArgs, args ...interface{}) {
	defer func() {
		if err := recover(); err != nil {
			funcName := getFunctionName(fn, fna)
			global.Error.Error("Cron job panicked:", err, "Function:", funcName)
			if warnHandler != nil {
				warnHandler(funcName, err)
			}
		}
	}()

	if fn != nil {
		funcName := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
		global.Info.Info("Executing cron job:", funcName)
		if err := fn(); err != nil {
			global.Error.Error("Cron job failed:", err, "Function:", funcName)
			if warnHandler != nil {
				warnHandler(funcName, err)
			}
		}
	} else if fna != nil {
		funcName := runtime.FuncForPC(reflect.ValueOf(fna).Pointer()).Name()
		global.Info.Info("Executing cron job with args:", funcName)
		if err := fna(args...); err != nil {
			global.Error.Error("Cron job with args failed:", err, "Function:", funcName)
			if warnHandler != nil {
				warnHandler(funcName, err)
			}
		}
	}
}

func getFunctionName(fn CronProcessor, fna CronProcessorWithArgs) string {
	if fn != nil {
		return runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	} else if fna != nil {
		return runtime.FuncForPC(reflect.ValueOf(fna).Pointer()).Name()
	}
	return "unknown"
}
