package permission

import (
	"fmt"
	"sort"

	"github.com/iznilul/soa-common/global"
	"github.com/iznilul/soa-common/global/constant"
	"github.com/iznilul/soa-common/global/constant/enum"
	"github.com/iznilul/soa-common/model/permission"
	resp "github.com/iznilul/soa-common/response/permission"
	"github.com/pkg/errors"
)

var PermissionMap map[int]permission.Permission
var PermissionURLMap map[string]bool
var PermissionModuleList []permission.Permission

func InitPermission() error {
	db := global.GormDB
	var perm []permission.Permission
	db = db.Model(permission.Permission{}).Find(&perm)
	if err := db.Error; err != nil {
		return errors.New(fmt.Sprintf("初始化权限失败：%s", err.Error()))
	}

	PermissionMap = make(map[int]permission.Permission)
	PermissionURLMap = make(map[string]bool)
	for _, v := range perm {
		PermissionMap[v.ID] = v
		if v.Type == constant.PermissionModule && v.ParentID != nil {
			PermissionModuleList = append(PermissionModuleList, v)
		} else if v.Type == constant.PermissionFunction || v.Type == constant.PermissionData {
			PermissionURLMap[v.Name] = true
		}
	}
	return nil
}

func GenPermissionTree(node *resp.PermissionTreeVO, permissions []permission.Permission) {
	for _, perm := range permissions {
		if perm.ParentID != nil && *perm.ParentID == node.ID {
			child := resp.PermissionTreeVO{
				ID:      perm.ID,
				Comment: *perm.Comment,
				Type:    perm.Type,
			}
			GenPermissionTree(&child, permissions)
			node.Children = append(node.Children, child)
		}
	}
}

func GetPermissionTree() []resp.PermissionTreeVO {
	db := global.GormDB

	var root resp.PermissionTreeVO
	var permissions []permission.Permission
	var vo []resp.PermissionTreeVO

	db.Model(&permission.Permission{}).Order("type asc").Find(&permissions)

	for _, perm := range permissions {
		if perm.ParentID == nil {
			root = resp.PermissionTreeVO{
				ID:      perm.ID,
				Comment: *perm.Comment,
				Type:    perm.Type,
			}
			break
		}
	}
	GenPermissionTree(&root, permissions)
	vo = append(vo, root)
	return vo
}

func GetPermissionGroupTree() []resp.PermissionTreeVO {
	var permissions []permission.Permission
	var vo []resp.PermissionTreeVO
	basicID := 0
	root := resp.PermissionTreeVO{
		ID:       basicID,
		Comment:  "权限组",
		Children: []resp.PermissionTreeVO{},
	}

	global.GormDB.Model(&permission.Permission{}).Where("`group` IS NOT NULL").Order("`group` asc").Find(&permissions)

	// Group permissions by their group field
	groupedPermissions := make(map[int][]permission.Permission)
	for _, perm := range permissions {
		if perm.Group != nil {
			groupedPermissions[*perm.Group] = append(groupedPermissions[*perm.Group], perm)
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
			groupNode := resp.PermissionTreeVO{
				ID:      basicID,
				Comment: groupName,
			}

			// Add permissions as children to the group node
			for _, perm := range groupPermissions {
				permNode := resp.PermissionTreeVO{
					ID:      perm.ID,
					Comment: *perm.Comment,
					Type:    perm.Type,
				}
				groupNode.Children = append(groupNode.Children, permNode)
			}

			root.Children = append(root.Children, groupNode)
		}
	}

	vo = append(vo, root)
	return vo
}

func GetPermissionByUserID(userID string) []permission.Permission {
	db := global.GormDB
	var permissions []permission.Permission

	permissionIDs := GetUserPermission(userID)

	db.Model(&permission.Permission{}).Where("id IN (?)", permissionIDs).Find(&permissions)

	return permissions
}

func GetPermissionButtonMapByUserID(userID string) map[string]bool {
	db := global.GormDB
	var permissions []permission.Permission

	permissionIDs := GetUserPermission(userID)

	db.Model(&permission.Permission{}).Where("id IN (?)", permissionIDs).Where("type = ?", constant.PermissionFrontEnd).Find(&permissions)

	result := make(map[string]bool)
	for _, perm := range permissions {
		result[perm.Name] = true
	}
	return result
}

func GetPermissionMenuByUserID(userID string) []permission.Permission {
	db := global.GormDB
	var permissions []permission.Permission

	permissionIDs := GetUserPermission(userID)

	db.Model(&permission.Permission{}).Where("id IN (?)", permissionIDs).Where("type = ?", constant.PermissionMenu).Find(&permissions)

	return permissions
}

func GetPermissionIDListByUserID(userID string) []int {
	db := global.GormDB
	var permissionIDList []int
	db.Model(&permission.UserPermission{}).Where("user_id = ?", userID).Pluck("permission_id", &permissionIDList)
	return permissionIDList
}

func GetOperatorLeaderPermissionUserIDs() []string {
	var result []permission.Permission
	for _, perm := range PermissionMap {
		if (perm).Name == constant.PermissionCouldDistribute {
			result = append(result, perm)
		}
	}
	return GetUserIDByPermissions(result)
}

func GetUserIDByPermissions(permissions []permission.Permission) []string {
	db := global.GormDB
	var userIDs []string
	var userPermission []permission.UserPermission
	var permissionIDs []int

	for _, perm := range permissions {
		permissionIDs = append(permissionIDs, perm.ID)
	}

	db.Model(&permission.UserPermission{}).Where("permission_id IN (?)", permissionIDs).Find(&userPermission)

	for _, user := range userPermission {
		userIDs = append(userIDs, user.UserID)
	}
	return userIDs
}

func GetPermissionsByIDList(permissionIDList []int) []permission.Permission {
	db := global.GormDB
	var permissions []permission.Permission
	db.Model(&permission.Permission{}).Where("id IN (?)", permissionIDList).Find(&permissions)
	return permissions
}

func GetUrlPermissionsByIDList(permissionIDList []int) []permission.Permission {
	db := global.GormDB
	var permissions []permission.Permission
	db.Model(&permission.Permission{}).Where("id IN (?)", permissionIDList).Where("type IN (?)", []int{constant.PermissionFunction, constant.PermissionData}).Find(&permissions)
	return permissions
}
