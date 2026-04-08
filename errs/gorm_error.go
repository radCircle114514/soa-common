package errs

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// HandleGormError maps GORM errors to user-friendly messages
func HandleGormError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return WrapError{Msg: "记录未找到"}
	}

	if errors.Is(err, gorm.ErrInvalidTransaction) {
		return WrapError{Msg: "无效的事务"}
	}

	if errors.Is(err, gorm.ErrNotImplemented) {
		return WrapError{Msg: "功能未实现"}
	}

	if errors.Is(err, gorm.ErrMissingWhereClause) {
		return WrapError{Msg: "缺少WHERE条件"}
	}

	if errors.Is(err, gorm.ErrUnsupportedRelation) {
		return WrapError{Msg: "不支持的关联关系"}
	}

	if errors.Is(err, gorm.ErrPrimaryKeyRequired) {
		return WrapError{Msg: "需要主键"}
	}

	if errors.Is(err, gorm.ErrModelValueRequired) {
		return WrapError{Msg: "需要模型值"}
	}

	if errors.Is(err, gorm.ErrInvalidData) {
		return WrapError{Msg: "无效的数据"}
	}

	if errors.Is(err, gorm.ErrInvalidField) {
		return WrapError{Msg: "无效的字段"}
	}

	if errors.Is(err, gorm.ErrInvalidValue) {
		return WrapError{Msg: "无效的值"}
	}

	if errors.Is(err, gorm.ErrEmptySlice) {
		return WrapError{Msg: "空切片"}
	}

	if errors.Is(err, gorm.ErrDryRunModeUnsupported) {
		return WrapError{Msg: "不支持DryRun模式"}
	}

	// For other GORM errors or database errors
	return WrapError{Msg: fmt.Sprintf("数据库操作失败: %s", err.Error())}
}
