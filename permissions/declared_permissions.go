package permissions

type DeclaredPermission struct {
	PermissionCode string
	PermissionName string
	PermissionType string
	ResourceCode   string
	GroupCode      string
	Description    string
}

func DeclaredPermissions() []DeclaredPermission {
	return []DeclaredPermission{
		{
			PermissionCode: "article:read",
			PermissionName: "查看文章",
			PermissionType: "READ",
			ResourceCode:   "article",
			GroupCode:      "SYSTEM",
			Description:    "文章列表与详情查看",
		},
		{
			PermissionCode: "article:write",
			PermissionName: "管理文章",
			PermissionType: "WRITE",
			ResourceCode:   "article",
			GroupCode:      "SYSTEM",
			Description:    "文章创建、编辑、删除",
		},
	}
}
