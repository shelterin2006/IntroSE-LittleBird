package fg07devconfig

import (
	"context"
	"reflect"
	"testing"
)

func TestEnabledRequiresExplicitLocalModeAndRealSessions(t *testing.T) {
	for _, tc := range []struct {
		name     string
		env      string
		flag     string
		fixture  string
		enabled  bool
		rejected bool
	}{
		{name: "default off", env: "development"},
		{name: "explicit off", env: "staging", flag: "false"},
		{name: "development enabled", env: "development", flag: "true", enabled: true},
		{name: "production", env: "production", flag: "true", rejected: true},
		{name: "staging", env: "staging", flag: "true", rejected: true},
		{name: "unset environment", flag: "true", rejected: true},
		{name: "static learner", env: "development", flag: "true", fixture: "learner", rejected: true},
		{name: "explicit static principal setting", env: "development", flag: "true", fixture: "none", rejected: true},
		{name: "invalid opt-in", env: "development", flag: "yes", rejected: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enabled, err := Enabled(tc.env, tc.flag, tc.fixture)
			if enabled != tc.enabled || (err != nil) != tc.rejected {
				t.Fatalf("enabled=%t, err=%v", enabled, err)
			}
		})
	}
}

func TestLocalDatabaseConfigRejectsSharedAndNonlocalTargets(t *testing.T) {
	for _, tc := range []struct {
		name     string
		dsn      string
		rejected bool
	}{
		{name: "loopback", dsn: "postgres://learner@127.0.0.1:55438/littlebird_fg07_dev?sslmode=disable"},
		{name: "IPv6", dsn: "postgres://learner@[::1]:55438/littlebird_fg07_dev?sslmode=disable"},
		{name: "localhost", dsn: "host=localhost dbname=littlebird_fg07_dev sslmode=disable"},
		{name: "local socket", dsn: "host=/tmp/littlebird dbname=littlebird_fg07_dev sslmode=disable"},
		{name: "shared database", dsn: "host=localhost dbname=littlebird sslmode=disable", rejected: true},
		{name: "remote host", dsn: "host=postgres.example.test dbname=littlebird_fg07_dev", rejected: true},
		{name: "remote fallback", dsn: "host=127.0.0.1,postgres.example.test dbname=littlebird_fg07_dev", rejected: true},
		{name: "remote IP", dsn: "host=192.0.2.4 dbname=littlebird_fg07_dev", rejected: true},
		{name: "invalid", dsn: "postgres://%", rejected: true},
		{name: "missing", rejected: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := LocalDatabaseConfig(tc.dsn)
			if (err != nil) != tc.rejected {
				t.Fatalf("unexpected database validation result: %v", err)
			}
			if tc.rejected {
				return
			}
			if cfg.ConnConfig.Database != DatabaseName {
				t.Fatalf("unexpected database %q", cfg.ConnConfig.Database)
			}
			lookup := cfg.ConnConfig.LookupFunc
			locals, err := lookup(context.Background(), "localhost")
			if err != nil || !reflect.DeepEqual(locals, []string{"127.0.0.1", "::1"}) {
				t.Fatalf("localhost lookup %v, %v", locals, err)
			}
			if _, err := lookup(context.Background(), "postgres.example.test"); err == nil {
				t.Fatal("lookup accepted a remote hostname")
			}
		})
	}
}

func TestQARequiresStagingOptInAndRealSessions(t *testing.T) {
	for _, tc := range []struct {
		env, flag, principal string
		enabled, rejected    bool
	}{
		{env: "staging", flag: "true", enabled: true},
		{env: "staging", flag: "false"},
		{env: "production"},
		{env: "production", flag: "true", rejected: true},
		{env: "development", flag: "true", rejected: true},
		{env: "staging", flag: "true", principal: "learner", rejected: true},
		{env: "staging", flag: "yes", rejected: true},
	} {
		got, err := QAEnabled(tc.env, tc.flag, tc.principal)
		if got != tc.enabled || (err != nil) != tc.rejected {
			t.Errorf("QAEnabled(%q, %q, %q) = %v, %v", tc.env, tc.flag, tc.principal, got, err)
		}
	}
}

func TestQADatabaseRejectsSharedAndDevelopmentNames(t *testing.T) {
	if err := CheckQADatabase("postgres://localhost/littlebird_fg07_qa?sslmode=disable"); err != nil {
		t.Fatal(err)
	}
	for _, dsn := range []string{"", "postgres://%", "postgres://localhost/littlebird", "postgres://localhost/littlebird_fg07_dev"} {
		if err := CheckQADatabase(dsn); err == nil {
			t.Errorf("accepted unsafe QA DSN %q", dsn)
		}
	}
}
