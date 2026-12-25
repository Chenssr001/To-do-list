// 本文件描述用户相关的数据结构。
package auth

// User 是「能返回给客户端」的用户信息。
// 密码哈希不能出现在任何响应里
type User struct {
	ID       int
	Username string
}
