// Command kibtab starts the Kibtab instance.
//
// Kibtab turns a spreadsheet into a client for a relational database.
// Release v0.1.0 starts the instance and it answers a health check.
//
// The command reads PORT and KIBTAB_HOST for the listen address. It reads
// DATABASE_URL for the database. Release v0.3.0 connects to the database.
// It reads the address,
// it creates the PostgreSQL engine, and it runs the migrations at start.
//
// The command line interface is frozen at v1.0.0. The command holds no
// flag. An argument is a fault, so the command exits with code 1.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/kibtab/kibtab/internal/adapters/driven/postgres"
	driverhttp "github.com/kibtab/kibtab/internal/adapters/driver/http"
	"github.com/kibtab/kibtab/internal/core/ports"
	"github.com/kibtab/kibtab/internal/core/services"
	"github.com/kibtab/kibtab/internal/core/metrics"
)

// version is the Kibtab version. The plan in plan.md holds the releases.
// The build stamps a release binary; a plain build answers "devel".
var version = "devel"

// healthResponse is the body of GET /healthz.
type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// healthzHandler answers the health check with the status and the version.
func healthzHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	body := healthResponse{Status: "ok", Version: version}
	if err := encoder.Encode(body); err != nil {
		log.Printf("healthz: write response: %v", err)
	}
}

// metricsHandler answers GET /metrics with Prometheus text format metrics.
func metricsHandler(m *metrics.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		m.IncrRequestsByRoute(r.URL.Path, "/metrics")
		m.IncrRequestsTotal()
		m.WriteMetrics(w)
	}
}

// listenAddress reads the listen address from KIBTAB_HOST and PORT.
// It defaults to 127.0.0.1 on port 8080.
func listenAddress(getenv func(string) string) (string, error) {
	host := getenv("KIBTAB_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	raw := getenv("PORT")
	if raw == "" {
		return host + ":8080", nil
	}
	port, err := strconv.Atoi(raw)
	if err != nil {
		return "", err
	}
	if port < 1 || port > 65535 {
		return "", errInvalidPort{port: port}
	}
	return host + ":" + strconv.Itoa(port), nil
}

// errInvalidPort reports a PORT value outside the TCP port range.
type errInvalidPort struct {
	port int
}

func (e errInvalidPort) Error() string {
	return "PORT must be a TCP port number, got " + strconv.Itoa(e.port)
}

// checkDatabaseURL reads the database address. Release v0.3.0 uses it.
func checkDatabaseURL(getenv func(string) string) error {
	if getenv("DATABASE_URL") == "" {
		return errMissingDatabaseURL{}
	}
	return nil
}

// errMissingDatabaseURL reports an empty DATABASE_URL.
type errMissingDatabaseURL struct{}

func (e errMissingDatabaseURL) Error() string {
	return "DATABASE_URL is not set"
}

// dbEngine is the minimal interface that run needs from the database engine.
type dbEngine interface {
	Migrate(ctx context.Context) error
	PruneAudit(ctx context.Context) (int64, error)
	Dialect() ports.Dialect
	TableRegistry() ports.TableRegistry
	RowRepository() ports.RowRepository
	AuditWriter() ports.AuditWriter
	AuditReader() ports.AuditReader
	TransactionRunner() ports.TransactionRunner
	Close() error
}

// newEngine is the seam for creating the PostgreSQL engine.
// The test replaces it with a fake.
var newEngine = func(ctx context.Context, getenv func(string) string) (dbEngine, error) {
	return postgres.NewEngine(ctx, getenv)
}

// newMux builds the routes of the instance. It serves the health check.
// It serves the REST routes when the instance has a database.
// It serves the metrics endpoint at /metrics.
func newMux(api http.Handler, metrics *metrics.Metrics) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthzHandler)
	mux.HandleFunc("/metrics", metricsHandler(metrics))
	if api != nil {
		mux.Handle("/v1/", api)
	}
	return mux
}

// newAPI maps the ports of one engine onto the HTTP transport. It
// builds the sync service and it hands each port to the transport.
func newAPI(engine dbEngine, logger *slog.Logger) http.Handler {
	syncService := services.NewSyncService(
		engine.TableRegistry(),
		engine.RowRepository(),
		engine.AuditWriter(),
		engine.Dialect(),
		engine.TransactionRunner(),
	)
	return driverhttp.NewHandler(
		engine.TableRegistry(),
		engine.RowRepository(),
		engine.AuditReader(),
		syncService,
		logger,
	)
}

// run wires the adapters and it serves the instance. It returns the error
// from serve. The command logs the error and it exits.
func run(getenv func(string) string, stderr io.Writer) error {
	log.SetOutput(stderr)
	address, err := listenAddress(getenv)
	if err != nil {
		return err
	}
	var api http.Handler
	var m metrics.Metrics
	if err := checkDatabaseURL(getenv); err != nil {
		log.Printf("config: %v", err)
	} else {
		ctx := context.Background()
		engine, err := newEngine(ctx, getenv)
		if err != nil {
			return err
		}
		defer func() {
			if err := engine.Close(); err != nil {
				log.Printf("close: %v", err)
			}
		}()
		if err := engine.Migrate(ctx); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
		log.Printf("kibtab %s connected to the database", version)
		logger := slog.New(slog.NewTextHandler(stderr, nil))
		api = newAPI(engine, logger)
		api = metrics.TrackMetrics(api, &m)
		stop := startAuditRetention(engine)
		defer stop()
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	log.Printf("kibtab %s listens on http://%s", version, listener.Addr().String())
	return serve(listener, newMux(api, &m))
}

// serve holds the serve call of the standard library. The test replaces it.
var serve = http.Serve

// exit ends the process. The test replaces it.
var exit = os.Exit

func main() {
	if len(os.Args) > 1 {
		log.Printf("kibtab takes no argument, got %q", os.Args[1])
		exit(1)
		return
	}
	if err := run(os.Getenv, os.Stderr); err != nil {
		log.Printf("serve: %v", err)
		exit(1)
	}
}
