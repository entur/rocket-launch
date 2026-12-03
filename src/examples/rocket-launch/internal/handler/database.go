package handler

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/entur/go-logging"
	_ "github.com/lib/pq"
)

// DatabaseHandler provides endpoints to check connectivity to PostgreSQL instances.
type DatabaseHandler struct {
	mainDB *sql.DB
	maiDB  *sql.DB
}

// NewDatabaseHandler creates a DatabaseHandler with connections to two PostgreSQL instances.
// Either connection may be nil if configuration is missing.
func NewDatabaseHandler(mainDB, maiDB *sql.DB) *DatabaseHandler {
	return &DatabaseHandler{mainDB: mainDB, maiDB: maiDB}
}

// OpenPostgresDB opens a connection pool to a PostgreSQL instance on localhost.
func OpenPostgresDB(port, user, password string) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=localhost port=%s user=%s password=%s dbname=postgres sslmode=disable", port, user, password)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	return db, nil
}

// MainDB handles GET /db/main and reports connectivity to the main PostgreSQL instance.
func (h *DatabaseHandler) MainDB(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling main database request")

	if h.mainDB == nil {
		logging.Warn().Msg("main database not configured")
		http.Error(w, "main database not configured", http.StatusServiceUnavailable)
		return
	}
	if err := h.mainDB.PingContext(r.Context()); err != nil {
		logging.Error().Err(err).Msg("main database ping failed")
		http.Error(w, fmt.Sprintf("main database connection failed: %v", err), http.StatusServiceUnavailable)
		return
	}
	logging.Info().Msg("main database ping successful")
	fmt.Fprintln(w, "main database: OK")
}

// MAIDB handles GET /db/mai and reports connectivity to the MAI PostgreSQL instance.
func (h *DatabaseHandler) MAIDB(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling MAI database request")

	if h.maiDB == nil {
		logging.Warn().Msg("MAI database not configured")
		http.Error(w, "MAI database not configured", http.StatusServiceUnavailable)
		return
	}
	if err := h.maiDB.PingContext(r.Context()); err != nil {
		logging.Error().Err(err).Msg("MAI database ping failed")
		http.Error(w, fmt.Sprintf("MAI database connection failed: %v", err), http.StatusServiceUnavailable)
		return
	}
	logging.Info().Msg("MAI database ping successful")
	fmt.Fprintln(w, "MAI database: OK")
}
