// 后端入口。这里只做启动和关闭，具体的装配代码在 internal/app 里。
package main

import (
	"log"

	"todoapi/internal/app"
	"todoapi/internal/config"
)

func main() {
	// 先读配置。环境变量优先，没设就用默认值。
	// 数据库文件的默认位置是「运行 go run 的那个目录」，也就是 backend/todo.db；
	// 监听地址默认只对本机回环，不对局域网开放。
	cfg := config.Load()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer application.Close()

	if err := application.Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
