package user_schema

import "github.com/adtkcn/x_null"

// UserInfoResp 用户信息响应
type UserInfoResp struct {
	ID            string      `json:"id"`                                   // 用户id
	Email         string      `json:"email"`                                // 邮箱
	Nickname      string      `json:"nickname"`                             // 昵称
	Avatar        string      `json:"avatar"`                               // 头像
	Phone         string      `json:"phone"`                                // 手机号
	PhoneCode     string      `json:"phone_code"`                           // 区号
	Status        uint8       `json:"status" enums:"0,1"`                   // 状态：0正常，1禁用
	LastLoginIp   string      `json:"last_login_ip"`                        // 最后登录ip
	LastLoginTime x_null.Time `json:"last_login_time" swaggertype:"string"` // 最后登录时间
	CreateTime    x_null.Time `json:"create_time" swaggertype:"string"`     // 创建时间
}

// UpdateUserReq 更新用户信息请求
type UpdateUserReq struct {
	Nickname string `json:"nickname" binding:"omitempty,min=2,max=20" label:"昵称"` // 昵称
	Avatar   string `json:"avatar"   binding:"omitempty"              label:"头像"` // 头像
}

// ChangePasswordReq 修改密码请求
type ChangePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required"            label:"原密码"`   // 原密码
	NewPassword string `json:"new_password" binding:"required,min=6,max=32" label:"新密码"` // 新密码
}

type UserPrimarykey struct {
	Id string `json:"id" form:"id"` // 主键
}

type UserListReq struct {
	Keyword         x_null.String `json:"keyword" form:"keyword" swaggertype:"string"`                     // 邮箱/昵称/手机号模糊匹配
	Status          x_null.String `json:"status" form:"status" swaggertype:"string"`                       // 0正常 1禁用
	CreateTimeStart x_null.String `json:"create_time_start" form:"create_time_start" swaggertype:"string"` // 开始创建时间
	CreateTimeEnd   x_null.String `json:"create_time_end" form:"create_time_end" swaggertype:"string"`     // 结束创建时间
}

type UserEditReq struct {
	Id        string        `json:"id" binding:"required" swaggertype:"string"` // 主键
	Nickname  x_null.String `json:"nickname" swaggertype:"string"`              // 昵称
	Avatar    x_null.String `json:"avatar" swaggertype:"string"`                // 头像
	Phone     x_null.String `json:"phone" swaggertype:"string"`                 // 手机号
	PhoneCode x_null.String `json:"phone_code" swaggertype:"string"`            // 手机区号
	Status    x_null.Int64  `json:"status" swaggertype:"integer" enums:"0,1"`   // 状态: 0正常 1禁用
}

// UserDisableReq 禁用/启用
type UserDisableReq struct {
	Id     string `json:"id" binding:"required"` // 用户id
	Status uint8  `json:"status"`                // 0正常 1禁用
}

type UserResp struct {
	Id            string      `json:"id"`                                   // 用户id
	Email         string      `json:"email"`                                // 邮箱
	Nickname      string      `json:"nickname"`                             // 昵称
	Avatar        string      `json:"avatar"`                               // 头像
	Phone         string      `json:"phone"`                                // 手机号
	PhoneCode     string      `json:"phone_code"`                           // 区号
	Status        uint8       `json:"status" enums:"0,1"`                   // 状态：0正常，1禁用
	LastLoginIp   string      `json:"last_login_ip"`                        // 最后登录ip
	LastLoginTime x_null.Time `json:"last_login_time" swaggertype:"string"` // 最后登录时间
	CreateTime    x_null.Time `json:"create_time" swaggertype:"string"`     // 创建时间
}
