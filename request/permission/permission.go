package permission

type CreateUserPermissionAO struct {
	UserID       string   `json:"user_id"`
	PermissionID []string `json:"permission_id"`
}
