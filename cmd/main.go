package main

import (
	"context"
	"log/slog"
	"os"

	valkeyadapter "github.com/hditx/eccomere/internal/adapters/valkey"
	"github.com/hditx/eccomere/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING",
				"host=localhost user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}

	defer conn.Close(ctx)

	logger.Info("Connected to database", "dsn", cfg.db.dsn)

	valkeyClient, err := valkeyadapter.NewClient(valkeyadapter.Config{
		Addr:     env.GetString("VALKEY_ADDR", "localhost:6379"),
		Password: env.GetString("VALKEY_PASSWORD", ""),
	})
	if err != nil {
		panic(err)
	}
	defer valkeyClient.Close()

	logger.Info("Connected to Valkey", "addr", env.GetString("VALKEY_ADDR", "localhost:6379"))

	api := application{
		config: cfg,
		db:     conn,
		cache:  valkeyadapter.NewCache(valkeyClient),
	}

	if err := api.run(api.mount()); err != nil {
		slog.Error("Server has failed to start", "error", err)
		os.Exit(1)
	}
}
