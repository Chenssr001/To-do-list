// 后端入口。这里只做「装配」：打开数据库，装好路由，然后开始监听。
// 具体的业务代码在 internal/ 里。
package main

import (
	"log"

	"todoapi/internal/api"
	"todoapi/internal/config"
	"todoapi/internal/service"
	"todoapi/internal/store"
)

func main() {
	// 0. 先读配置。环境变量优先，没设就用默认值。
	//    数据库文件的默认位置是「运行 go run 的那个目录」，也就是 backend/todo.db；
	//    监听地址默认只对本机回环，不对局域网开放。
	cfg := config.Load()

	// 1. 打开数据库（顺带建表）
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatal("数据库打不开：", err)
	}
	defer st.Close()

	// 2. 数一遍每张表的行数打出来。既是自检（表没建好会报错），
	//    也方便你看数据现在长什么样。
	//    注意这里没有 SQL —— 数行数是 store 的方法。
	counts, err := st.TableCounts()
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range counts {
		log.Printf("数据库就绪：表 %s 现有 %d 条", item.Table, item.Count)
	}

	// 3. 把业务层装起来：它需要 store 和「票的有效期」。
	//    TTL 来自配置，默认 7 天，可以用环境变量 TODO_SESSION_TTL 改。
	auth := service.NewAuth(st, cfg.SessionTTL)
	memo := service.NewMemo(st)

	// 4. 起服务
	log.Println("后端已启动：http://" + cfg.Addr)
	if err := api.NewServer(auth, memo).Router().Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
