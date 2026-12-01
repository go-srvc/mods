package pgxmod_test

import (
	"github.com/exaring/otelpgx"
	"github.com/go-srvc/mods/pgxmod"
	"github.com/go-srvc/srvc"
	semconv "go.opentelemetry.io/otel/semconv/v1.30.0"
)

func ExampleNew() {
	srvc.RunAndExit(
		pgxmod.New(
			pgxmod.WithOtel("user=foo dbname=bar sslmode=disable",
				otelpgx.WithTracerAttributes(semconv.DBSystemNamePostgreSQL),
			),
		),
	)
}
