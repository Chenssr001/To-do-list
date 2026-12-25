package app

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/auth"
	"todoapi/internal/config"
	"todoapi/internal/infra"
	"todoapi/internal/memo"
)

type App struct {
	db      *sql.DB
	handler http.Handler
}

func New(cfg config.Config) (*App, error) {
	// 1. 打开数据库（顺带建表）
	db, err := infra.OpenDatabase(cfg.DBPath)
	if err != nil {
		return nil, err
	}

	// 2. 把业务层装起来：它需要仓储和「票的有效期」。
	authService := auth.NewService(
		auth.NewSQLiteRepository(db),
		cfg.SessionTTL,
	)
	authHandler := auth.NewHandler(authService)

	memoService := memo.NewService(memo.NewSQLiteRepository(db))
	memoHandler := memo.NewHandler(memoService)

	// gin.Default() 自带 Logger（请求日志）和 Recovery（panic 兜底）两个中间件
	router := gin.Default()
	api := router.Group("/api")

	authHandler.RegisterRoutes(api.Group("/auth"))

	memoHandler.RegisterRoutes(api.Group("/memos", authHandler.RequireAuth()))

	return &App{db: db, handler: router}, nil
}

func (a *App) Run(address string) error {
	// 3. 起服务
	log.Println("后端已启动：http://" + address)
	return http.ListenAndServe(address, a.handler)
}

func (a *App) Close() error {
	return a.db.Close()
}
