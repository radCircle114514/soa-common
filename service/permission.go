package service

import (
	"fmt"
	"sort"

	"github.com/iznilul/soa-common/global"
	"github.com/iznilul/soa-common/global/constant"
	"github.com/iznilul/soa-common/global/constant/enum"
	"github.com/iznilul/soa-common/model"
	"github.com/iznilul/soa-common/response"
	"github.com/pkg/errors"
)

var PermissionMap map[int]model.Permission
var PermissionURLMap map[string]bool
var PermissionModuleList []model.Permission

func InitPermission() error {
	db := global.GormDB
	var permission []model.Permission
	db = db.Model(model.Permission{}).Find(&permission)
	if err := db.Error; err != nil {
		return errors.New(fmt.Sprintf("初始化权限失败：%s", err.Error()))
	}

	PermissionMap = make(map[int]model.Permission)
	PermissionURLMap = make(map[string]bool)
	for _, v := range permission {
		PermissionMap[v.ID] = v
		if v.Type == constant.PermissionModule && v.ParentID != nil {
			PermissionModuleList = append(PermissionModuleList, v)
		} else if v.Type == constant.PermissionFunction || v.Type == constant.PermissionData {
			PermissionURLMap[v.Name] = true
		}
	}
	return nil
}

func GenPermissionTree(node *response.PermissionTreeVO, permissions []model.Permission) {
	for _, permission := range permissions {
		if permission.ParentID != nil && *permission.ParentID == node.ID {
			child := response.PermissionTreeVO{
				ID:      permission.ID,
				Comment: *permission.Comment,
				Type:    permission.Type,
			}
			GenPermissionTree(&child, permissions)
			node.Children = append(node.Children, child)
		}
	}
}

func GetPermissionTree() []response.PermissionTreeVO {
	db := global.GormDB

	var root response.PermissionTreeVO
	var permissions []model.Permission
	var vo []response.PermissionTreeVO

	db.Model(&model.Permission{}).Order("type asc").Find(&permissions)

	for _, permission := range permissions {
		if permission.ParentID == nil {
			root = response.PermissionTreeVO{
				ID:      permission.ID,
				Comment: *permission.Comment,
				Type:    permission.Type,
			}
			break
		}
	}
	GenPermissionTree(&root, permissions)
	vo = append(vo, root)
	return vo
}

func GetPermissionGroupTree() []response.PermissionTreeVO {
	var permissions []model.Permission
	var vo []response.PermissionTreeVO
	basicID := 0
	root := response.PermissionTreeVO{
		ID:       basicID,
		Comment:  "权限组",
		Children: []response.PermissionTreeVO{},
	}

	global.GormDB.Model(&model.Permission{}).Where("`group` IS NOT NULL").Order("`group` asc").Find(&permissions)

	// Group permissions by their group field
	groupedPermissions := make(map[int][]model.Permission)
	for _, permission := range permissions {
		if permission.Group != nil {
			groupedPermissions[*permission.Group] = append(groupedPermissions[*permission.Group], permission)
		}
	}

	// Get sorted group IDs
	var groupIDs []int
	for groupID := range groupedPermissions {
		groupIDs = append(groupIDs, groupID)
	}
	sort.Ints(groupIDs)

	// Create children nodes for each group in order
	for _, groupID := range groupIDs {
		basicID--
		groupPermissions := groupedPermissions[groupID]
		if groupName, nameExists := enum.PermissionGroupNameMap[groupID]; nameExists {
			groupNode := response.PermissionTreeVO{
				ID:      basicID,
				Comment: groupName,
			}

			// Add permissions as children to the group node
			for _, permission := range groupPermissions {
				permissionNode := response.PermissionTreeVO{
					ID:      permission.ID,
					Comment: *permission.Comment,
					Type:    permission.Type,
				}
				groupNode.Children = append(groupNode.Children, permissionNode)
			}

			root.Children = append(root.Children, groupNode)
		}
	}

	vo = append(vo, root)
	return vo
}

func GetPermissionByUserID(userID string) []model.Permission {
	db := global.GormDB
	var permissions []model.Permission

	permissionIDs := GetUserPermission(userID)

	db.Model(&model.Permission{}).Where("id IN (?)", permissionIDs).Find(&permissions)

	return permissions
}

func GetPermissionButtonMapByUserID(userID string) map[string]bool {
	db := global.GormDB
	var permissions []model.Permission

	permissionIDs := GetUserPermission(userID)

	db.Model(&model.Permission{}).Where("id IN (?)", permissionIDs).Where("type = ?", constant.PermissionFrontEnd).Find(&permissions)

	result := make(map[string]bool)
	for _, permission := range permissions {
		result[permission.Name] = true
	}
	return result
}

func GetPermissionMenuByUserID(userID string) []model.Permission {
	db := global.GormDB
	var permissions []model.Permission

	permissionIDs := GetUserPermission(userID)

	db.Model(&model.Permission{}).Where("id IN (?)", permissionIDs).Where("type = ?", constant.PermissionMenu).Find(&permissions)

	return permissions
}

func GetPermissionIDListByUserID(userID string) []int {
	db := global.GormDB
	var permissionIDList []int
	db.Model(&model.UserPermission{}).Where("user_id = ?", userID).Pluck("permission_id", &permissionIDList)
	return permissionIDList
}

func GetOperatorLeaderPermissionUserIDs() []string {
	var result []model.Permission
	for _, permission := range PermissionMap {
		if (permission).Name == constant.PermissionCouldDistribute {
			result = append(result, permission)
		}
	}
	return GetUserIDByPermissions(result)
}

func GetUserIDByPermissions(permissions []model.Permission) []string {
	db := global.GormDB
	var userIDs []string
	var userPermission []model.UserPermission
	var permissionIDs []int

	for _, permission := range permissions {
		permissionIDs = append(permissionIDs, permission.ID)
	}

	db.Model(&model.UserPermission{}).Where("permission_id IN (?)", permissionIDs).Find(&userPermission)

	for _, user := range userPermission {
		userIDs = append(userIDs, user.UserID)
	}
	return userIDs
}

func GetPermissionsByIDList(permissionIDList []int) []model.Permission {
	db := global.GormDB
	var permissions []model.Permission
	db.Model(&model.Permission{}).Where("id IN (?)", permissionIDList).Find(&permissions)
	return permissions
}

func GetUrlPermissionsByIDList(permissionIDList []int) []model.Permission {
	db := global.GormDB
	var permissions []model.Permission
	db.Model(&model.Permission{}).Where("id IN (?)", permissionIDList).Where("type IN (?)", []int{constant.PermissionFunction, constant.PermissionData}).Find(&permissions)
	return permissions
}
