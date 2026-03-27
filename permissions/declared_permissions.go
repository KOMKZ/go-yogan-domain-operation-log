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
			PermissionCode: "operation_log:read",
			PermissionName: "查看操作日志",
			PermissionType: "READ",
			ResourceCode:   "operation_log",
			GroupCode:      "SYSTEM",
			Description:    "操作日志查询与审计查看",
		},
		{
			PermissionCode: "operation_log:write",
			PermissionName: "管理操作日志",
			PermissionType: "WRITE",
			ResourceCode:   "operation_log",
			GroupCode:      "SYSTEM",
			Description:    "操作日志导出与清理任务",
		},
	}
}
