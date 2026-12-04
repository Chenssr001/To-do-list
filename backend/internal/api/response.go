// 响应的形状（DTO，Data Transfer Object，数据传输对象）。
//
// 为什么不让 model.Memo 直接出门？
// 因为 model 是「数据库里的东西长什么样」，DTO 是「客户端看到什么」。
// 现在是同一份形状，但明天就不一定了 —— 那时候只改这个文件。
package api

import "todoapi/internal/model"

// MemoDTO 是一条待办在响应里的样子。
type MemoDTO struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// toMemoDTO 领域对象 → 响应对象。
func toMemoDTO(m model.Memo) MemoDTO {
	return MemoDTO{ID: m.ID, Title: m.Title, Done: m.Done}
}

// toMemoDTOs 处理列表。
// 用 make(..., 0, len) 保证「没有数据」时也返回合法 JSON。
func toMemoDTOs(list []model.Memo) []MemoDTO {
	out := make([]MemoDTO, 0, len(list))
	for _, m := range list {
		out = append(out, toMemoDTO(m))
	}
	return out
}

// UserDTO 是一个用户在响应里的样子。
//
// 它只有 id 和 username：库里存的 password_hash 没有对应字段，
// 所以「不小心把哈希吐出去」这条路从结构上就走不通。
type UserDTO struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// toUserDTO 领域对象 → 响应对象。
func toUserDTO(u model.User) UserDTO {
	return UserDTO{ID: u.ID, Username: u.Username}
}
