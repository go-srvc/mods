[![](https://pkg.go.dev/badge/github.com/go-srvc/mods/pgxmod.svg)](https://pkg.go.dev/github.com/go-srvc/mods/pgxmod)

# pgxmod

pgxmod wraps native [pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool) as a module and closes the connection pool gracefully when the application exits.

Use this module when you want the native pgx interface. To use pgx as a `database/sql` driver, see [sqlmod](https://github.com/go-srvc/mods/blob/main/sqlmod) or [sqlxmod](https://github.com/go-srvc/mods/blob/main/sqlxmod).

```go
package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/exaring/otelpgx"
	"github.com/go-srvc/mods/httpmod"
	"github.com/go-srvc/mods/pgxmod"
	"github.com/go-srvc/mods/sigmod"
	"github.com/go-srvc/srvc"
	semconv "go.opentelemetry.io/otel/semconv/v1.30.0"
)

func main() {
	db := pgxmod.New(
		pgxmod.WithOtel(os.Getenv("DSN"),
			otelpgx.WithTracerAttributes(semconv.DBSystemNamePostgreSQL),
		),
	)
	srvc.RunAndExit(
		sigmod.New(os.Interrupt),
		db,
		httpmod.New(
			httpmod.WithAddr(":8080"),
			httpmod.WithHandler(handler(db)),
		),
	)
}

func handler(db *pgxmod.Pool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var version string
		if err := db.Pool().QueryRow(r.Context(), "SELECT version()").Scan(&version); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "db version: %s\n", version)
	})
}
```
