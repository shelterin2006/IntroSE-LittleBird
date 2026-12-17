// Package fg07devconfig validates the disposable local configuration shared
// by the proposed FG07 development API and bootstrap.
package fg07devconfig

import (
	"context"
	"fmt"
	"net"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DatabaseName   = "littlebird_fg07_dev"
	QADatabaseName = "littlebird_fg07_qa"
)

func QAEnabled(appEnv, flag, devPrincipal string) (bool, error) {
	switch flag {
	case "", "false":
		return false, nil
	case "true":
		if appEnv != "staging" || devPrincipal != "" {
			return false, fmt.Errorf("FG07_STAGING_QA_ENABLED requires APP_ENV=staging and real sessions")
		}
		return true, nil
	default:
		return false, fmt.Errorf("FG07_STAGING_QA_ENABLED must be true or false")
	}
}

func CheckQADatabase(databaseURL string) error {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if databaseURL == "" || err != nil || cfg.ConnConfig.Database != QADatabaseName {
		return fmt.Errorf("FG07 staging QA requires the dedicated %s database", QADatabaseName)
	}
	return nil
}

func Enabled(appEnv, flag, devPrincipal string) (bool, error) {
	switch flag {
	case "", "false":
		return false, nil
	case "true":
		if appEnv != "development" {
			return false, fmt.Errorf("FG07_DEV_ENABLED=true requires APP_ENV=development")
		}
		if devPrincipal != "" {
			return false, fmt.Errorf("FG07 development requires real sessions and an empty DEV_PRINCIPAL")
		}
		return true, nil
	default:
		return false, fmt.Errorf("FG07_DEV_ENABLED must be true or false")
	}
}

func LocalDatabaseConfig(databaseURL string) (*pgxpool.Config, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("FG07 development requires DATABASE_URL")
	}
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("FG07 development database configuration is invalid")
	}
	connection := cfg.ConnConfig
	if connection.Database != DatabaseName {
		return nil, fmt.Errorf("FG07 development requires the disposable %s database", DatabaseName)
	}
	if !isLocalHost(connection.Host) {
		return nil, fmt.Errorf("FG07 development requires loopback PostgreSQL or a local Unix socket")
	}
	for _, fallback := range connection.Fallbacks {
		if !isLocalHost(fallback.Host) {
			return nil, fmt.Errorf("FG07 development requires local PostgreSQL fallback hosts")
		}
	}
	// Pin loopback resolution so a hosts or DNS override cannot make a
	// validated localhost setting dial a remote machine.
	connection.LookupFunc = func(_ context.Context, host string) ([]string, error) {
		if host == "localhost" {
			return []string{"127.0.0.1", "::1"}, nil
		}
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return []string{host}, nil
		}
		return nil, fmt.Errorf("FG07 development refused a non-loopback hostname")
	}
	return cfg, nil
}

func isLocalHost(host string) bool {
	if host == "localhost" || filepath.IsAbs(host) {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func OpenLocalDatabase(ctx context.Context, cfg *pgxpool.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open FG07 development database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping FG07 development database: %w", err)
	}
	return pool, nil
}
