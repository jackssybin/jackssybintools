package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/admin"
	"tools.jackssybin.cn/tools/internal/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	databasePath := os.Getenv("TOOLS_DB_PATH")
	if databasePath == "" {
		databasePath = "var/data/tools.db"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, databasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	store := admin.NewStore(db, "local-password-reset-does-not-create-sessions")
	username, err := readSecret("管理员用户名（输入不回显）：", os.Stdin.Fd())
	if err != nil {
		return err
	}
	password, err := readSecret("新密码（至少 12 位，输入不回显）：", os.Stdin.Fd())
	if err != nil {
		return err
	}
	confirmation, err := readSecret("再次输入新密码：", os.Stdin.Fd())
	if err != nil {
		return err
	}
	if password != confirmation {
		return fmt.Errorf("两次输入的密码不一致")
	}
	if err := store.ResetPassword(ctx, strings.TrimSpace(username), password); err != nil {
		return err
	}
	fmt.Println("密码已重置，该账号的旧登录会话已失效。")
	return nil
}
