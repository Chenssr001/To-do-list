// 待办的业务规则。
package memo

import "errors"

// 待办不存在和不属于当前用户，两种情况合并成一个错误：对外的回答都是 404「没有这条待办」。防止通过试探知道id是否存在
var ErrMemoNotFound = errors.New("没有这条待办")

type Repository interface {
	List(userID int) ([]Memo, error)
	Create(userID int, title string) (Memo, error)
	Update(userID, id int, change MemoChange) (Memo, bool, error)
	Delete(userID, id int) (bool, error)
}



// Service 管待办相关的业务。
type Service struct {
	repository Repository
}

// NewService 是构造函数。
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}



// List 返回某个人的全部待办。
func (s *Service) List(userID int) ([]Memo, error) {
	// 错误直接透传，下同
	return s.repository.List(userID)
}

// Create 新增一条待办，返回带 id 的完整记录。
func (s *Service) Create(userID int, title string) (Memo, error) {
	return s.repository.Create(userID, title)
}

// Update 改一条待办。
func (s *Service) Update(userID, id int, change MemoChange) (Memo, error) {
	updated, found, err := s.repository.Update(userID, id, change)
	if err != nil {
		return Memo{}, err
	}
	if !found {
		// 错误：可能是 id 不存在，可能是这条存在但属于别人。上层不需要区分，所以统一返回 ErrMemoNotFound
		return Memo{}, ErrMemoNotFound
	}
	return updated, nil
}

// Delete 删一条待办。删不到东西就是 ErrMemoNotFound。
func (s *Service) Delete(userID, id int) error {
	found, err := s.repository.Delete(userID, id)
	if err != nil {
		return err
	}
	if !found {
		return ErrMemoNotFound
	}
	return nil
}
