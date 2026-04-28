package permission

type PermissionTreeVO struct {
	ID       int                 `json:"id"`
	Comment  string              `json:"comment"`
	Type     int                  `json:"type"`
	Children []PermissionTreeVO   `json:"children"`
}
