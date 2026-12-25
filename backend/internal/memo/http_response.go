package memo

// 用响应对象让业务对象和传输对象解耦，以便将来单独调整响应形状。
// memoResponse 是一条待办在响应里的样子。
type memoResponse struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// 领域对象 → 响应对象。
func toMemoResponse(item Memo) memoResponse {
	return memoResponse{ID: item.ID, Title: item.Title, Done: item.Done}
}

// toMemoResponses 处理列表。
// 用 make(..., 0, len) 保证「没有数据」时也返回合法 JSON。
func toMemoResponses(items []Memo) []memoResponse {
	output := make([]memoResponse, 0, len(items))
	for _, item := range items {
		output = append(output, toMemoResponse(item))
	}
	return output
}
