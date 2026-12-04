// 本文件描述待办的数据结构
package model

// Memo 是一条待办。
type Memo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// MemoInput 是客户端「提交上来」的东西。

// Done 在这里出现，是因为 PUT 是「整体替换」：前端勾选时，要把 title 和 done 一起送回来，服务端不留残余状态。
type MemoInput struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}
