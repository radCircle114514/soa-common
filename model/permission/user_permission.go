package permission

/**
 * @Author: prince.lee <leeprince@foxmail.com>
 * @Date:   2024-04-21 14:49:24
 * @Desc:   user_permission 表
 */

type UserPermission struct {
	ID           int64  `gorm:"column:id;primaryKey;type:int(11);autoIncrement" json:"id"`
	UserID       string `gorm:"column:user_id;type:varchar(30);not null;" json:"user_id"`
	PermissionID int64  `gorm:"column:permission_id;type:int(11);not null;" json:"permission_id"`
}

// 获取结构体对应的表名方法
func (m *UserPermission) TableName() string {
	return "user_permission"
}
