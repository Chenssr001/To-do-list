// 待办的业务规则。

package service

import (
	"errors"

	"todoapi/internal/model"
	"todoapi/internal/store"
)

// 待办不存在和不属于当前用户，两种情况合并成一个错误：对外的回答都是 404「没有这条待办」。防止通过试探知道id是否存在
var ErrMemoNotFound = errors.New("没有这条待办")

// Memo 管待办相关的业务。
type Memo struct {
	store *store.Store
}

// NewMemo 是构造函数。
func NewMemo(st *store.Store) *Memo {
	return &Memo{store: st}
}

// List 返回某个人的全部待办。
func (m *Memo) List(userID int) ([]model.Memo, error) {
	// 错误直接透传，下同
	return m.store.List(userID)
}

// Create 新增一条待办，返回带 id 的完整记录。
func (m *Memo) Create(userID int, title string) (model.Memo, error) {
	return m.store.Create(userID, title)
}

// Update 改一条待办。
func (m *Memo) Update(userID, id int, in model.MemoInput) (model.Memo, error) {
	memo, found, err := m.store.Update(userID, id, in)
	if err != nil {
		return model.Memo{}, err
	}
	if !found {
		// 合并错误（调用方）：可能是 id 不存在，可能是这条存在但属于别人。上层不需要区分，所以统一返回 ErrMemoNotFound
		return model.Memo{}, ErrMemoNotFound
	}
	return memo, nil
}

// Delete 删一条待办。删不到东西就是 ErrMemoNotFound。
func (m *Memo) Delete(userID, id int) error {
	found, err := m.store.Delete(userID, id)
	if err != nil {
		return err
	}
	if !found {
		return ErrMemoNotFound
	}
	return nil
}
