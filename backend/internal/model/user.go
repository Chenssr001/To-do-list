// 本文件描述用户相关的数据结构。
package model

// User 是「能返回给客户端」的用户信息。
// 密码哈希不能出现在任何响应里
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
