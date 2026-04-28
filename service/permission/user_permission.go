package permission

import (
	"strconv"

	"github.com/iznilul/soa-common/errs"
	"github.com/iznilul/soa-common/global"
	"github.com/iznilul/soa-common/global/constant"
	"github.com/iznilul/soa-common/model/permission"
	req "github.com/iznilul/soa-common/request/permission"
	"gorm.io/gorm"
)

func CreateUserPermission(ao req.CreateUserPermissionAO) {
	tx := global.GormDB
	userID := ao.UserID
	permissionID := ao.PermissionID

	var userPermissions []permission.UserPermission

	result := FilterPermissionIDs(permissionID)

	for _, id := range result {
		atoi, err := strconv.Atoi(id)
		if err != nil {
			panic(errs.AppError{Kind: errs.KindValidation, PublicMsg: "参数错误"})
		}
		userPermission := permission.UserPermission{
			UserID:       userID,
			PermissionID: int64(atoi),
		}
		userPermissions = append(userPermissions, userPermission)
	}

	err := tx.Transaction(func(tx *gorm.DB) error {
		db1 := tx.Delete(&permission.UserPermission{}, "user_id = ?", userID)
		if err := db1.Error; err != nil {
			return err
		}
		db2 := tx.CreateInBatches(&userPermissions, len(userPermissions))
		if err := db2.Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		panic(errs.AppError{Kind: errs.KindBusiness, PublicMsg: "分配权限失败"})
	}
}

func GetUserPermission(userID string) []string {
	var permissionIDs []string
	var userPermissions []permission.UserPermission
	err := global.GormDB.Where("user_id = ?", userID).Select("permission_id").Find(&userPermissions).Error
	if err != nil {
		panic(errs.AppError{Kind: errs.KindBusiness, PublicMsg: "获取权限失败"})
	}

	for _, userPermission := range userPermissions {
		permissionIDs = append(permissionIDs, strconv.FormatInt(userPermission.PermissionID, 10))
	}
	return permissionIDs
}

func FilterPermissionIDs(permissionIDs []string) []string {
	var result []string
	for _, permID := range permissionIDs {
		atoi, _ := strconv.Atoi(permID)
		if atoi <= 0 {
			continue
		}
		perm, err := PermissionMap[atoi]
		if !err {
			panic(errs.AppError{Kind: errs.KindBusiness, PublicMsg: "权限不存在"})
		}
		if perm.Type != constant.PermissionModule {
			result = append(result, permID)
		}
	}
	return result
}
