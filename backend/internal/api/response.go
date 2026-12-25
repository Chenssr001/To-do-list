// 响应的形状（DTO，Data Transfer Object，数据传输对象）。
//
// 本文件的设定是为了让领域对象（model）和响应对象（DTO）解耦。以便于将来更改响应对象的形状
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
type UserDTO struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// toUserDTO 领域对象 → 响应对象。
func toUserDTO(u model.User) UserDTO {
	return UserDTO{ID: u.ID, Username: u.Username}
}
