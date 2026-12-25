// 本文件描述待办的数据结构。
package memo

// Memo 是一条待办。
type Memo struct {
	ID    int
	Title string
	Done  bool
}

type MemoChange struct {
	Title string
	Done  bool
}
