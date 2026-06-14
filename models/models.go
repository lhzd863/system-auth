package models

// ========== 用户相关结构体 ==========

// UserLogin 用户登录请求
type UserLogin struct {
	UserName string `json:"user_name"`
	Password string `json:"password"`
}

// UserRegister 用户注册请求
type UserRegister struct {
	UserName string `json:"user_name"`
	Password string `json:"password"`
	Contact  string `json:"contact"`
}

// UserResetPassword 用户重置密码请求
type UserResetPassword struct {
	UserName    string `json:"user_name"`
	Password    string `json:"password"`
	NewPassword string `json:"newpassword"`
}

// UserUpdate 用户更新请求
type UserUpdate struct {
	UserId      string    `json:"user_id"`
	Contact     string `json:"contact"`
	Description string `json:"description"`
}

// UserModule 用户模块请求
type UserModule struct {
	UserName string `json:"user_name"`
}

// UserSave 用户保存请求
type UserSave struct {
	UserId      string   `json:"user_id"`
	Contact     string   `json:"contact"`
	Enable      string   `json:"enable"`
	Description string   `json:"description"`
	Role        []string `json:"role"`
}

// UserDel 用户删除请求
type UserDel struct {
	UserId string `json:"user_id"`
}

// ========== 角色相关结构体 ==========

// RoleSave 角色保存请求
type RoleSave struct {
	RoleId      string    `json:"role_id"`
	Enable      string `json:"enable"`
	Description string `json:"description"`
}

// RoleAdd 角色添加请求
type RoleAdd struct {
	RoleName    string `json:"role_name"`
	Description string `json:"description"`
}

// RoleDel 角色删除请求
type RoleDel struct {
	RoleId string `json:"role_id"`
}

// RoleMenuSave 角色菜单保存请求
type RoleMenuSave struct {
	RoleId  string   `json:"role_id"`
	MenuArr []string `json:"menu_arr"`
}

// ========== 菜单相关结构体 ==========

// MenuRoleModule 菜单角色模块请求
type MenuRoleModule struct {
	RoleId string `json:"role_id"`
}

// MenuDelModule 菜单删除请求
type MenuDelModule struct {
	MenuId string `json:"menu_id"`
}

// MenuUserModule 菜单用户模块请求
type MenuUserModule struct {
	UserName string `json:"user_name"`
}

// ========== 租户相关结构体 ==========

// TenantUserSave 租户用户保存请求
type TenantUserSave struct {
	TenantId string `json:"tenant_id"`
	UserArr  []string  `json:"user_arr"`
}

// ========== 通用响应结构体 ==========

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// ========== 上下文结构体 ==========

// UserContext 用户上下文（用于中间件传递用户信息）
type UserContext struct {
	UserId   string    `json:"user_id"`
	Username string `json:"username"`
	Tenant   string `json:"tenant"`
	Roles    []string `json:"roles"`
}

// ========== 分页相关结构体 ==========

// PageRequest 分页请求
type PageRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Keyword  string `json:"keyword" form:"keyword"`
}

// PageResponse 分页响应
type PageResponse struct {
	Total int64       `json:"total"`
	List  interface{} `json:"list"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

// ========== 菜单相关完整结构体（如果需要） ==========

// Menu 菜单结构体
type Menu struct {
	Id         string    `json:"id"`
	MenuId     string    `json:"menu_id"`
	ParentId   string    `json:"parent_id"`
	MenuName   string `json:"menu_name"`
	MenuType   string `json:"menu_type"`
	MenuPath   string `json:"menu_path"`
	MenuIcon   string `json:"menu-icon"`
	Permission string `json:"permission"`
	Enable     string `json:"enable"`
	Sort       int    `json:"sort"`
	CreateTime string `json:"create_time"`
	UpdateTime string `json:"update_time"`
	Children   []Menu `json:"children,omitempty"`
}

// ========== 用户完整结构体（如果需要） ==========

// User 用户结构体
type User struct {
	Id          string    `json:"id"`
	UserId      string    `json:"user_id"`
	UserName    string `json:"user_name"`
	Password    string `json:"password,omitempty"`
	Contact     string `json:"contact"`
	Enable      string `json:"enable"`
	Description string `json:"description"`
	CreateTime  string `json:"create_time"`
	UpdateTime  string `json:"update_time"`
}

// ========== 角色完整结构体（如果需要） ==========

// Role 角色结构体
type Role struct {
	Id          string    `json:"id"`
	RoleId      string    `json:"role_id"`
	RoleName    string `json:"role_name"`
	Description string `json:"description"`
	Enable      string `json:"enable"`
	CreateTime  string `json:"create_time"`
	UpdateTime  string `json:"update_time"`
}

// ========== 工具函数 ==========

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data interface{}) Response {
	return Response{
		Code:    0,
		Message: "success",
		Data:    data,
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
		Data:    []interface{}{},
	}
}

// NewPageResponse 创建分页响应
func NewPageResponse(list interface{}, total int64, page, size int) PageResponse {
	return PageResponse{
		Total: total,
		List:  list,
		Page:  page,
		Size:  size,
	}
}