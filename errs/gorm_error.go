package errs

import (
	"errors"

	"gorm.io/gorm"
)

// HandleGormError maps GORM errors to user-friendly messages
func HandleGormError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return AppError{Kind: KindNotFound, PublicMsg: "记录未找到", Err: err, Code: CodeNotFound}
	}

	if errors.Is(err, gorm.ErrInvalidTransaction) {
		return AppError{Kind: KindDependency, PublicMsg: "数据库事务异常", Err: err, Code: CodeDependency}
	}

	if errors.Is(err, gorm.ErrNotImplemented) {
		return AppError{Kind: KindInternal, PublicMsg: "功能未实现", Err: err, Code: CodeInternal}
	}

	if errors.Is(err, gorm.ErrMissingWhereClause) {
		return AppError{Kind: KindValidation, PublicMsg: "缺少WHERE条件", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrUnsupportedRelation) {
		return AppError{Kind: KindValidation, PublicMsg: "不支持的关联关系", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrPrimaryKeyRequired) {
		return AppError{Kind: KindValidation, PublicMsg: "需要主键", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrModelValueRequired) {
		return AppError{Kind: KindValidation, PublicMsg: "需要模型值", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrInvalidData) {
		return AppError{Kind: KindValidation, PublicMsg: "无效的数据", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrInvalidField) {
		return AppError{Kind: KindValidation, PublicMsg: "无效的字段", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrInvalidValue) {
		return AppError{Kind: KindValidation, PublicMsg: "无效的值", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrEmptySlice) {
		return AppError{Kind: KindValidation, PublicMsg: "空切片", Err: err, Code: CodeValidation}
	}

	if errors.Is(err, gorm.ErrDryRunModeUnsupported) {
		return AppError{Kind: KindValidation, PublicMsg: "不支持DryRun模式", Err: err, Code: CodeValidation}
	}

	// For other GORM/database errors, return safe message and keep root cause in Err.
	return AppError{Kind: KindDependency, PublicMsg: "数据库操作失败", Err: err, Code: CodeDependency, Retryable: true}
}
