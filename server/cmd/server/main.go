// 服务入口：读配置文件与命令行参数，装配依赖，启动 HTTP 服务
//
// 配置优先级：内置默认值 → -config 指定的 JSON → 命令行显式参数。
// 只监听本机回环地址，别改成 0.0.0.0：接口能直接驱动你的浏览器。
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"webwright/server/internal/agent"
	"webwright/server/internal/handler"
	"webwright/server/internal/store"
	"webwright/server/internal/vlogs"
)

// config 配置文件的字段，与 config.json 一一对应
type config struct {
	Addr         string `json:"addr"`         // 监听地址，默认 127.0.0.1:50050
	DBPath       string `json:"dbPath"`       // SQLite 路径，默认 data/webwright.db
	AuthUser     string `json:"authUser"`     // 登录用户名；与 authPassword 同时为空则不校验
	AuthPassword string `json:"authPassword"` // 登录密码
}

func main() {
	cfgPath := flag.String("config", "", "配置文件路径（config.json）")
	addr := flag.String("addr", "", "监听地址，覆盖配置文件")
	dbPath := flag.String("db", "", "SQLite 路径，覆盖配置文件")
	user := flag.String("user", "", "用户名，覆盖配置文件")
	pass := flag.String("pass", "", "密码，覆盖配置文件")
	flag.Parse()

	cfg := config{Addr: "127.0.0.1:50050", DBPath: "data/webwright.db"}

	if *cfgPath != "" {
		raw, err := os.ReadFile(*cfgPath)
		if err != nil {
			log.Fatalf("读配置文件失败 %s: %v", *cfgPath, err)
		}
		if err := json.Unmarshal(raw, &cfg); err != nil {
			log.Fatalf("解析配置文件失败 %s: %v", *cfgPath, err)
		}
	}

	// 命令行参数优先级最高
	if *addr != "" {
		cfg.Addr = *addr
	}
	if *dbPath != "" {
		cfg.DBPath = *dbPath
	}
	if *user != "" {
		cfg.AuthUser = *user
	}
	if *pass != "" {
		cfg.AuthPassword = *pass
	}

	vlogs.Init(vlogs.Config{})

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		log.Fatalf("创建数据目录失败 %s: %v", filepath.Dir(cfg.DBPath), err)
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("打开数据库失败 %s: %v", cfg.DBPath, err)
	}
	defer st.Close()

	mux := http.NewServeMux()
	guard := handler.NewAuth(cfg.AuthUser, cfg.AuthPassword)
	handler.Register(mux, st, agent.NewHub(), guard)

	log.Printf("webwright-lite 已启动：http://%s （db=%s，鉴权=%v）", cfg.Addr, cfg.DBPath, guard.Enabled())
	if err := http.ListenAndServe(cfg.Addr, guard.Wrap(mux)); err != nil {
		log.Fatalf("服务退出: %v", err)
	}
}
