package auth

// 用响应对象让业务对象和传输对象解耦，以便将来单独调整响应形状。
// userResponse 是一个用户在响应里的样子。
type userResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// 领域对象 → 响应对象。
func toUserResponse(user User) userResponse {
	return userResponse{ID: user.ID, Username: user.Username}
}
