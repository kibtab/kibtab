package postgres

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kibtab/kibtab/internal/core/ports"
)

// EnvKeyTables is the environment variable that holds the comma-separated
// table list.
const EnvKeyTables = "KIBTAB_TABLES"

// EnvKeyMaxConns is the environment variable that holds the pool size.
const EnvKeyMaxConns = "KIBTAB_DB_MAX_CONNS"

// EnvKeyMinConns is the environment variable that holds the pool minimum.
const EnvKeyMinConns = "KIBTAB_DB_MIN_CONNS"

// EnvKeyQueryTimeout is the environment variable that holds the time limit
// for one query.
const EnvKeyQueryTimeout = "KIBTAB_DB_QUERY_TIMEOUT"

// defaultQueryTimeout is the time limit for one query when the environment
// holds no value for EnvKeyQueryTimeout.
const defaultQueryTimeout = 30 * time.Second

// EnvKeyTestDatabaseURL is the environment variable that points the
// integration tests at a PostgreSQL instance.
const EnvKeyTestDatabaseURL = "KIBTAB_TEST_DATABASE_URL"

// Engine holds the PostgreSQL connection pool and the table list.
type Engine struct {
	pool          *pgxpool.Pool
	dialect       Dialect
	tables        []string
	queryTimeout  time.Duration
	retentionDays int
	registry      *TableRegistry
	repository    *RowRepository
	audit         *AuditRepository
	runner        *TransactionRunner
}

// Compile-time proof that Engine methods satisfy the port interfaces.
var (
	_ ports.Dialect           = Dialect{}
	_ ports.TableRegistry     = (*TableRegistry)(nil)
	_ ports.RowRepository     = (*RowRepository)(nil)
	_ ports.AuditWriter       = (*AuditRepository)(nil)
	_ ports.AuditReader       = (*AuditRepository)(nil)
	_ ports.TransactionRunner = (*TransactionRunner)(nil)
)

// NewEngine builds the PostgreSQL engine from a database URL and an
// environment getter. It parses the pool settings, reads the table list,
// and runs the migrations.
func NewEngine(ctx context.Context, getenv func(string) string) (*Engine, error) {
	url := getenv("DATABASE_URL")
	if url == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}

	if max := getenv(EnvKeyMaxConns); max != "" {
		maxConns, err := strconv.Atoi(max)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", EnvKeyMaxConns, err)
		}
		config.MaxConns = int32(maxConns)
	}
	if min := getenv(EnvKeyMinConns); min != "" {
		minConns, err := strconv.Atoi(min)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", EnvKeyMinConns, err)
		}
		config.MinConns = int32(minConns)
	}

	queryTimeout, err := parseQueryTimeout(getenv)
	if err != nil {
		return nil, err
	}
	// The server stops a query at the limit, so the timeout holds for each
	// statement on each connection.
	config.ConnConfig.RuntimeParams["statement_timeout"] =
		strconv.FormatInt(queryTimeout.Milliseconds(), 10)

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	tables := ParseTableList(getenv(EnvKeyTables))

	retentionDays, err := parseRetentionDays(getenv)
	if err != nil {
		return nil, err
	}

	engine := &Engine{
		pool:          pool,
		dialect:       Dialect{},
		tables:        tables,
		queryTimeout:  queryTimeout,
		retentionDays: retentionDays,
	}
	engine.registry = NewTableRegistry(pool, tables)
	engine.repository = NewRowRepository(pool, engine.dialect)
	engine.audit = NewAuditRepository(pool, engine.dialect)
	engine.runner = NewTransactionRunner(pool)

	return engine, nil
}

// Close releases the connection pool. The caller must not use the engine
// after close.
func (e *Engine) Close() error {
	e.pool.Close()
	return nil
}

// Migrate runs the metadata schema migrations. The caller should call this
// once at start-up, before any other query.
func (e *Engine) Migrate(ctx context.Context) error {
	return Migrate(ctx, e.pool)
}

// Dialect returns the Dialect port for PostgreSQL.
func (e *Engine) Dialect() ports.Dialect {
	return e.dialect
}

// TableRegistry returns the TableRegistry port.
func (e *Engine) TableRegistry() ports.TableRegistry {
	return e.registry
}

// RowRepository returns the RowRepository port.
func (e *Engine) RowRepository() ports.RowRepository {
	return e.repository
}

// AuditWriter returns the AuditWriter port.
func (e *Engine) AuditWriter() ports.AuditWriter {
	return e.audit
}

// AuditReader returns the AuditReader port.
func (e *Engine) AuditReader() ports.AuditReader {
	return e.audit
}

// TransactionRunner returns the TransactionRunner port.
func (e *Engine) TransactionRunner() ports.TransactionRunner {
	return e.runner
}

// Pool returns the connection pool. It is used by tests that need direct
// access to the database.
func (e *Engine) Pool() *pgxpool.Pool {
	return e.pool
}

// Tables returns the parsed table list.
func (e *Engine) Tables() []string {
	return append([]string(nil), e.tables...)
}

// QueryTimeout returns the time limit for one query.
func (e *Engine) QueryTimeout() time.Duration {
	return e.queryTimeout
}

// parseQueryTimeout reads the query timeout from the environment. It
// returns the default when the variable is empty. A value that is no
// duration or a value below one millisecond returns an error.
func parseQueryTimeout(getenv func(string) string) (time.Duration, error) {
	raw := getenv(EnvKeyQueryTimeout)
	if raw == "" {
		return defaultQueryTimeout, nil
	}
	timeout, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", EnvKeyQueryTimeout, err)
	}
	if timeout < time.Millisecond {
		return 0, fmt.Errorf("%s must be at least 1ms, got %s",
			EnvKeyQueryTimeout, raw)
	}
	return timeout, nil
}
