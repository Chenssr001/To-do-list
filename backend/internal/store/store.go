// Package store 负责和数据库打交道：打开、建表、增删改查。
package store

import (
	"database/sql"
	"fmt"

	// 空导入：只为触发驱动的 init()，把 "sqlite" 这个名字注册进 database/sql
	_ "modernc.org/sqlite"
)

// Store 是「数据库的门把手」。

type Store struct {
	db *sql.DB
}


// 拆成数组，一条语句执行一次
var schema = []string{
	// 备忘录表
	`CREATE TABLE IF NOT EXISTS memos (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER REFERENCES users (id) ON DELETE CASCADE,
		title   TEXT    NOT NULL,
		done    INTEGER NOT NULL DEFAULT 0
	)`,

	// 用户表。
	`CREATE TABLE IF NOT EXISTS users (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		username      TEXT    NOT NULL COLLATE NOCASE UNIQUE,
		password_hash TEXT    NOT NULL,
		created_at    TEXT    NOT NULL DEFAULT (datetime('now'))
	)`,

	// 会话表（登录票）。
	`CREATE TABLE IF NOT EXISTS sessions (
		token      TEXT    PRIMARY KEY,
		user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
		expires_at INTEGER NOT NULL
	)`,

	// 查「某个人的待办」时用 user_id 过滤，建个索引
	`CREATE INDEX IF NOT EXISTS idx_memos_user ON memos (user_id)`,

	// 清理过期会话要按时间查，建个索引
	`CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions (expires_at)`,
}

// Open 打开数据库文件并确保表已建好。
// 路径由调用方传进来，这个包不关心文件该放在哪。
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// sql.Open 只是准备好一个连接池，并没有真的碰文件。
	// Ping 才会真正建立连接 —— 路径写错、目录没权限，都在这一步暴露。
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	// 建表。表已经存在时，这些语句什么也不做。
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			db.Close()
			return nil, err
		}
	}

	return &Store{db: db}, nil
}

// Close 关掉连接池。main 里 defer 它。
func (s *Store) Close() error {
	return s.db.Close()
}

// TableCount 是一张表的行数，给启动自检用。
type TableCount struct {
	Table string
	Count int
}

// tables 是业务表的名单，顺序就是启动日志里的顺序。
var tables = []string{"memos", "users", "sessions"}

// TableCounts 数一遍每张表有多少行。
func (s *Store) TableCounts() ([]TableCount, error) {
	out := make([]TableCount, 0, len(tables))
	for _, t := range tables {
		var n int
		if err := s.db.QueryRow("SELECT COUNT(*) FROM " + t).Scan(&n); err != nil {
			// 循环里的错误，包装时加上循环变量t，这是为了失败时能够定位
			return nil, fmt.Errorf("查 %s 的行数失败：%w", t, err)
		}
		out = append(out, TableCount{Table: t, Count: n})
	}
	return out, nil
}
