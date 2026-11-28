package database

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"oriental-systems/internal/config"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var Pool *pgxpool.Pool

func ConnectDb(databaseConfig *config.DatabaseConfig) (*pgxpool.Pool, error) {
	if Pool != nil {
		return Pool, nil
	}

	if databaseConfig == nil {
		return nil, fmt.Errorf("configuração do banco ausente")
	}

	var dsn string

	if databaseConfig.DatabaseURL != nil && *databaseConfig.DatabaseURL != "" {
		dsn = *databaseConfig.DatabaseURL
	} else {
		if databaseConfig.DbHost == nil ||
			databaseConfig.DbPort == nil ||
			databaseConfig.DbUserName == nil ||
			databaseConfig.DbPassword == nil ||
			databaseConfig.DbDatabase == nil {
			return nil, fmt.Errorf("configuração local do PostgreSQL incompleta")
		}

		dbURL := url.URL{
			Scheme: "postgres",
			User: url.UserPassword(
				*databaseConfig.DbUserName,
				*databaseConfig.DbPassword,
			),
			Host: net.JoinHostPort(*databaseConfig.DbHost, *databaseConfig.DbPort),
			Path: "/" + *databaseConfig.DbDatabase,
		}

		dsn = dbURL.String()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("erro ao configurar o pool do PostgreSQL: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		log.Fatal("Erro validar a conexão com o banco de dados:", err)
		return nil, err
	}

	Pool = pool
	return Pool, nil
}
