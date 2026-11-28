package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kibtab/kibtab/internal/core/domain"
	"github.com/kibtab/kibtab/internal/core/ports"
)

// TestEngineAccessors tests the Engine's port accessor methods.
func TestEngineAccessors(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	engine := &Engine{
		pool:    pool,
		dialect: Dialect{},
		tables:  []string{"users"},
	}
	engine.registry = NewTableRegistry(pool, []string{"users"})
	engine.repository = NewRowRepository(pool, Dialect{})
	engine.runner = NewTransactionRunner(pool)

	t.Run("Dialect returns a Dialect", func(t *testing.T) {
		d := engine.Dialect()
		if d.Quote("test") != `"test"` {
			t.Fatalf("Dialect.Quote: got %q, want %q", d.Quote("test"), `"test"`)
		}
	})

	t.Run("TableRegistry returns a working registry", func(t *testing.T) {
		reg := engine.TableRegistry()
		if reg == nil {
			t.Fatal("TableRegistry returned nil")
		}
	})

	t.Run("RowRepository returns a working repository", func(t *testing.T) {
		repo := engine.RowRepository()
		if repo == nil {
			t.Fatal("RowRepository returned nil")
		}
	})

	t.Run("AuditWriter returns a working writer", func(t *testing.T) {
		writer := engine.AuditWriter()
		if writer == nil {
			t.Fatal("AuditWriter returned nil")
		}
	})

	t.Run("AuditReader returns a working reader", func(t *testing.T) {
		reader := engine.AuditReader()
		if reader == nil {
			t.Fatal("AuditReader returned nil")
		}
	})

	t.Run("TransactionRunner returns a working runner", func(t *testing.T) {
		tr := engine.TransactionRunner()
		if tr == nil {
			t.Fatal("TransactionRunner returned nil")
		}
	})

	t.Run("Pool returns the connection pool", func(t *testing.T) {
		p := engine.Pool()
		if p == nil {
			t.Fatal("Pool returned nil")
		}
	})

	t.Run("Tables returns a copy", func(t *testing.T) {
		tables := engine.Tables()
		if len(tables) != 1 || tables[0] != "users" {
			t.Fatalf("Tables: got %v, want [users]", tables)
		}
		tables[0] = "hacked"
		if engine.tables[0] != "users" {
			t.Fatal("Tables returned a shared slice")
		}
	})
}

// TestNewEngineValidURL tests creating an engine with a valid DATABASE_URL.
func TestNewEngineValidURL(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return testEnvURL(t, "postgres")
		}
		return ""
	}

	engine, err := NewEngine(ctx, getenv)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer func() { _ = engine.Close() }()

	if err := engine.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
}

// TestNewEngineEmptyURL tests that NewEngine fails when DATABASE_URL is empty.
func TestNewEngineEmptyURL(t *testing.T) {
	ctx := context.Background()
	getenv := func(key string) string { return "" }

	_, err := NewEngine(ctx, getenv)
	if err == nil {
		t.Fatal("NewEngine with empty DATABASE_URL: got nil, want error")
	}
}

// TestNewEngineInvalidURL tests that NewEngine fails on a bad URL.
func TestNewEngineInvalidURL(t *testing.T) {
	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return "not-a-valid-url"
		}
		return ""
	}

	_, err := NewEngine(ctx, getenv)
	if err == nil {
		t.Fatal("NewEngine with invalid URL: got nil, want error")
	}
}

// TestNewEngineNegativeMaxConns tests that NewEngine rejects a negative pool size
// which causes pgxpool.NewWithConfig to fail.
func TestNewEngineNegativeMaxConns(t *testing.T) {
	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		if key == EnvKeyMaxConns {
			return "-1"
		}
		return ""
	}

	_, err := NewEngine(ctx, getenv)
	if err == nil {
		t.Fatal("NewEngine with negative max conns: got nil, want error")
	}
}

// TestNewEngineInvalidMaxConns tests that NewEngine rejects a bad pool size.
func TestNewEngineInvalidMaxConns(t *testing.T) {
	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		if key == EnvKeyMaxConns {
			return "not-a-number"
		}
		return ""
	}

	_, err := NewEngine(ctx, getenv)
	if err == nil {
		t.Fatal("NewEngine with bad max conns: got nil, want error")
	}
}

// TestNewEngineInvalidRetentionDays tests that NewEngine rejects a bad
// retention value.
func TestNewEngineInvalidRetentionDays(t *testing.T) {
	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		if key == EnvKeyAuditRetentionDays {
			return "ninety"
		}
		return ""
	}

	_, err := NewEngine(ctx, getenv)
	if err == nil {
		t.Fatal("NewEngine with bad retention days: got nil, want error")
	}
}

// TestNewEngineNegativeRetentionDays tests that NewEngine rejects a
// negative retention value.
func TestNewEngineNegativeRetentionDays(t *testing.T) {
	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		if key == EnvKeyAuditRetentionDays {
			return "-5"
		}
		return ""
	}

	_, err := NewEngine(ctx, getenv)
	if err == nil {
		t.Fatal("NewEngine with negative retention days: got nil, want error")
	}
}

// TestNewEngineInvalidMinConns tests that NewEngine rejects a bad pool minimum.
func TestNewEngineInvalidMinConns(t *testing.T) {
	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		if key == EnvKeyMinConns {
			return "not-a-number"
		}
		return ""
	}

	_, err := NewEngine(ctx, getenv)
	if err == nil {
		t.Fatal("NewEngine with bad min conns: got nil, want error")
	}
}

// TestNewEngineSetsPoolConfig tests that env vars are applied to the pool.
func TestNewEngineSetsPoolConfig(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	ctx := context.Background()
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return testEnvURL(t, "postgres")
		}
		if key == EnvKeyMaxConns {
			return "10"
		}
		if key == EnvKeyMinConns {
			return "2"
		}
		return ""
	}

	engine, err := NewEngine(ctx, getenv)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer func() { _ = engine.Close() }()

	stats := engine.Pool().Stat()
	if stats.MaxConns() != 10 {
		t.Fatalf("MaxConns: got %d, want 10", stats.MaxConns())
	}
}

// newTimeoutEngine builds an engine from a query timeout value. The test
// reads no database, because the pool opens no connection at build time.
func newTimeoutEngine(t *testing.T, value string) (*Engine, error) {
	t.Helper()
	getenv := func(key string) string {
		switch key {
		case "DATABASE_URL":
			return "postgres://localhost/kibtab"
		case EnvKeyQueryTimeout:
			return value
		}
		return ""
	}
	return NewEngine(context.Background(), getenv)
}

// TestNewEngineDefaultQueryTimeout tests that the engine holds 30s when the
// environment names no timeout.
func TestNewEngineDefaultQueryTimeout(t *testing.T) {
	engine, err := newTimeoutEngine(t, "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer func() { _ = engine.Close() }()

	if got := engine.QueryTimeout(); got != defaultQueryTimeout {
		t.Fatalf("QueryTimeout: got %s, want %s", got, defaultQueryTimeout)
	}

	params := engine.Pool().Config().ConnConfig.RuntimeParams
	if got := params["statement_timeout"]; got != "30000" {
		t.Fatalf("statement_timeout: got %q, want %q", got, "30000")
	}
}

// TestNewEngineSetsQueryTimeout tests that the engine passes the timeout to
// each connection and that PostgreSQL reads it in milliseconds.
func TestNewEngineSetsQueryTimeout(t *testing.T) {
	engine, err := newTimeoutEngine(t, "250ms")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer func() { _ = engine.Close() }()

	if got := engine.QueryTimeout(); got != 250*time.Millisecond {
		t.Fatalf("QueryTimeout: got %s, want 250ms", got)
	}

	params := engine.Pool().Config().ConnConfig.RuntimeParams
	if got := params["statement_timeout"]; got != "250" {
		t.Fatalf("statement_timeout: got %q, want %q", got, "250")
	}
}

// TestQueryTimeoutStopsASlowQuery tests that the database stops a statement
// at the limit of the engine.
func TestQueryTimeoutStopsASlowQuery(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	ctx := context.Background()
	getenv := func(key string) string {
		switch key {
		case "DATABASE_URL":
			return testEnvURL(t, "postgres")
		case EnvKeyQueryTimeout:
			return "50ms"
		}
		return ""
	}

	engine, err := NewEngine(ctx, getenv)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer func() { _ = engine.Close() }()

	if _, err := engine.Pool().Exec(ctx, "SELECT pg_sleep(1)"); err == nil {
		t.Fatal("pg_sleep: got nil, want a statement timeout error")
	}
}

// TestNewEngineBadQueryTimeout tests that the engine rejects a value that is
// no duration, a value of zero, a negative value, and a value below 1ms.
func TestNewEngineBadQueryTimeout(t *testing.T) {
	for _, value := range []string{"soon", "0s", "-1s", "500us"} {
		t.Run(value, func(t *testing.T) {
			engine, err := newTimeoutEngine(t, value)
			if err == nil {
				_ = engine.Close()
				t.Fatalf("NewEngine with %q: got nil, want error", value)
			}
		})
	}
}

// TestDialectImplementsPort is a compile-time check that Dialect satisfies
// the ports.Dialect interface.
func TestDialectImplementsPort(t *testing.T) {
	var _ ports.Dialect = Dialect{}
}

// TestRowRepositoryClosedPoolError tests that Read on a closed pool returns an error.
func TestRowRepositoryClosedPoolError(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	createTestTable(t, pool, "test_table", []string{"name"})

	repo := NewRowRepository(pool, Dialect{})
	pool.Close()

	cells, err := repo.Read(ctx, "test_table")
	if err == nil {
		t.Fatalf("Read on closed pool: got %v, want error", cells)
	}
}

// TestTableRegistryClosedPoolError tests that Metadata on a closed pool errors.
func TestTableRegistryClosedPoolError(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	reg := NewTableRegistry(pool, []string{"items"})
	pool.Close()

	_, err := reg.Metadata(ctx, "items")
	if err == nil {
		t.Fatal("Metadata on closed pool: got nil, want error")
	}
}

// TestTableRegistryListError tests that List propagates errors from Metadata.
func TestTableRegistryListError(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	reg := NewTableRegistry(pool, []string{"items"})
	pool.Close()

	_, err := reg.List(ctx)
	if err == nil {
		t.Fatal("List on closed pool: got nil, want error")
	}
}

// TestTableRegistryVersionError tests that Metadata returns an error when
// the version query fails due to missing migrations.
func TestTableRegistryVersionError(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	createTestTable(t, pool, "items", []string{"title", "price"})

	reg := NewTableRegistry(pool, []string{"items"})
	_, err := reg.Metadata(ctx, "items")
	if err == nil {
		t.Fatal("Metadata without migrations: got nil, want error")
	}
}

// TestRowRepositoryWriteToNonExistentTable tests that Write to a missing
// table returns an error.
func TestRowRepositoryWriteToNonExistentTable(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	repo := NewRowRepository(pool, Dialect{})

	err := repo.Write(ctx, "nonexistent_table_12345", "r1",
		[]domain.CellValue{{Field: "name", Value: "test"}})
	if err == nil {
		t.Fatal("Write to non-existent table: got nil, want error")
	}
}

// TestTransactionRunnerBeginError tests the Run method when the transaction
// cannot begin because the pool is closed.
func TestTransactionRunnerBeginError(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	runner := NewTransactionRunner(pool)
	pool.Close()

	err := runner.Run(func(ctx context.Context) error {
		return nil
	})
	if err == nil {
		t.Fatal("Run on closed pool: got nil, want error")
	}
}

// TestMigrateAcquireError tests that Migrate returns an error when it cannot
// acquire a connection.
func TestMigrateAcquireError(t *testing.T) {
	if !available(t) {
		t.Skip("no PostgreSQL available")
	}

	pool, cleanup := testSetup(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}

	pool.Close()

	pool2, err := pgxpool.NewWithConfig(ctx, pool.Config().Copy())
	if err != nil {
		t.Fatalf("create second pool: %v", err)
	}
	pool2.Close()

	err = Migrate(ctx, pool2)
	if err == nil {
		t.Fatal("Migrate on closed pool: got nil, want error")
	}
}
