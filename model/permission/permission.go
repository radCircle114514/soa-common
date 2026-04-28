package permission

/**
 * @Author: prince.lee <leeprince@foxmail.com>
 * @Date:   2024-04-22 16:52:11
 * @Desc:   permission 表
 */

type Permission struct {
	ID       int     `gorm:"column:id;primaryKey;type:int(11);" json:"id"`
	Name     string  `gorm:"column:name;type:varchar(50);not null;" json:"name"`
	Comment  *string `gorm:"column:comment;type:varchar(20);is null;" json:"comment"`
	ParentID *int    `gorm:"column:parent_id;type:int(11);is null;" json:"parent_id"`
	Type     int     `gorm:"column:type;type:int(11);not null;DEFAULT:1" json:"type"`
	Code     *string `gorm:"column:code;type:varchar(20);is null;" json:"code"`
	Group    *int    `gorm:"column:group;type:tinyint(1);" json:"group"`
}

// 获取结构体对应的表名方法
func (m *Permission) TableName() string {
	return "permission"
}
