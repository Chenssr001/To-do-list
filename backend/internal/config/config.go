// Package config 集中所有「可以从外面改」的设置。
package config

import (
	"os"
	"time"
)

// Config 是整个程序需要的配置。
type Config struct {
	DBPath     string        // 数据库文件放在哪
	Addr       string        // 监听哪个地址
	SessionTTL time.Duration // 登录票的有效期
}

// Load 读环境变量，读不到就用默认值。
func Load() Config {
	return Config{
		DBPath:     getenv("TODO_DB_PATH", "todo.db"),
		Addr:       getenv("TODO_ADDR", "127.0.0.1:8080"),
		SessionTTL: duration("TODO_SESSION_TTL", 7*24*time.Hour),
	}
}

// getenv 是本地小工具：环境变量没设、或者设成空串，都退回默认值。
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// duration 读一个时长（写法如 30m、168h、7m30s）。
// 写错了就当没设 —— 启动时用默认值跑起来，比直接崩掉友好。
func duration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
