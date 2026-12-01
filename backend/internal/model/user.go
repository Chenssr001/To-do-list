// 用户相关的数据结构。
package model

// User 是「能返回给客户端」的用户信息。
//
// 注意它没有 password_hash 字段 —— 这是故意的。
// 密码哈希这辈子都不该出现在任何响应里，连管理员界面都不给。
// 结构体里没有这个字段，就没法"不小心"把它序列化出去。
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// AuthInput 是注册和登录时客户端提交的东西。
// 两个接口共用同一个输入结构。
type AuthInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
