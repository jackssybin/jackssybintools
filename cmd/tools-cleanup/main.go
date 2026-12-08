package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, databasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	summary, err := analytics.New(db, "cleanup-does-not-hash-visitors").Cleanup(ctx)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(summary)
}
