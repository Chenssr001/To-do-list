// 待办的增删改查。
package memo

import "database/sql"

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}




// List 查出「某个人的」全部待办，按 id 从小到大。
func (r *SQLiteRepository) List(userID int) ([]Memo, error) {
	// Query 用于「可能有多行」的查询；QueryRow 用于「只想要一行」。
	rows, err := r.db.Query(
		"SELECT id, title, done FROM memos WHERE user_id = ? ORDER BY id",
		userID,
	)
	// 错误：查待办列表时连不上库、memos 表不存在或 SQL 语法错误，一条数据都取不回来
	if err != nil {
		return nil, err
	}
	// 游标用完必须关闭，否则连接不会还给连接池。defer 保证函数退出时一定执行。
	defer rows.Close()

	// 注意这里是「空切片」，不是 var output []Memo。nil 切片序列化成 JSON 是 null，空切片才是 []。
	// 接口约定「永远返回数组」，没数据就是空数组 —— 前端拿到 null 会当场崩掉。
	output := make([]Memo, 0)

	// Next() 每调用一次，游标前移一行；返回 false 表示不能再前进了。
	for rows.Next() {
		var item Memo
		var done int // SQLite 没有布尔类型，done 是 0 / 1 的整数

		if err := rows.Scan(&item.ID, &item.Title, &done); err != nil {
			// 错误：游标前进了，但 Scan 失败了，可能是类型不匹配、列数不对等
			return nil, err
		}
		item.Done = done != 0
		output = append(output, item)
	}
	if err := rows.Err(); err != nil {
		// 错误：读到部分数据，出错了，没读完
		return nil, err
	}
	return output, nil
}

// Create 插入一条待办，返回带自增 id 的完整记录。
func (r *SQLiteRepository) Create(userID int, title string) (Memo, error) {
	result, err := r.db.Exec(
		"INSERT INTO memos (user_id, title, done) VALUES (?, ?, 0)",
		userID, title,
	)
	if err != nil {
		// 错误：磁盘满了
		return Memo{}, err
	}

	// 插入之后，数据库知道新行的 id，但我们的结构体还不知道。LastInsertId 就是去问这一句。
	id, err := result.LastInsertId()
	if err != nil {
		// 兜底错误：插入已成功但拿不到新行的自增 id
		return Memo{}, err
	}
	return Memo{ID: int(id), Title: title, Done: false}, nil
}

// Update 改一条。第二个返回值表示「有没有找到这一条」。
// 此处需要调用方遵守先判error，再判bool的顺序。
func (r *SQLiteRepository) Update(userID, id int, change MemoChange) (Memo, bool, error) {
	// Go 的 bool 不能直接塞进 SQLite 的 INTEGER 列，显式转成 0 / 1
	done := 0
	if change.Done {
		done = 1
	}

	result, err := r.db.Exec(
		"UPDATE memos SET title = ?, done = ? WHERE id = ? AND user_id = ?",
		change.Title, done, id, userID,
	)
	if err != nil {
		// 错误：磁盘IO出错
		// 这里也返回了false，是防止调用方忘了判error就判bool
		return Memo{}, false, err
	}

	// RowsAffected 告诉你「刚才这条语句改到了几行」。
	// 0 行 = 不存在，或者不是你的 —— 两种对外都算「没有这条」。
	affected, err := result.RowsAffected()
	if err != nil {
		// 错误：驱动报不出受影响行数--连接已经失效
		return Memo{}, false, err
	}
	if affected == 0 {
		// 错误：可能是 id 不存在，可能是这条存在但属于别人。上层不需要区分，所以统一返回 false
		return Memo{}, false, nil
	}
	return Memo{ID: id, Title: change.Title, Done: change.Done}, true, nil
}

// Delete 删一条。第二个返回值表示「有没有删到东西」。
func (r *SQLiteRepository) Delete(userID, id int) (bool, error) {
	result, err := r.db.Exec(
		"DELETE FROM memos WHERE id = ? AND user_id = ?",
		id, userID,
	)
	if err != nil {
		// 错误：磁盘 IO 出错
		return false, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		// 错误：驱动报不出受影响行数--连接已经失效
		return false, err
	}
	// 错误：没有删到东西
	return affected > 0, nil
}
