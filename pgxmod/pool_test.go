package pgxmod_test

import (
	"errors"
	"testing"

	"github.com/exaring/otelpgx"
	"github.com/go-srvc/mods/pgxmod"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	semconv "go.opentelemetry.io/otel/semconv/v1.30.0"
)

const dsn = "user=foo dbname=bar sslmode=disable"

func TestPool(t *testing.T) {
	pool, err := pgxpool.New(t.Context(), dsn)
	require.NoError(t, err)

	p := pgxmod.New(
		pgxmod.WithPool(pool),
	)
	require.NoError(t, p.Init())
	assert.Equal(t, pool, p.Pool())
	require.Equal(t, "pgxmod", p.ID())

	runAndStop(t, p)
}

func TestPool_WithDSN(t *testing.T) {
	p := pgxmod.New(
		pgxmod.WithDSN(dsn),
	)
	require.NoError(t, p.Init())
	require.NotNil(t, p.Pool())

	runAndStop(t, p)
}

func TestPool_WithConfig(t *testing.T) {
	cfg, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	cfg.MaxConns = 3

	p := pgxmod.New(
		pgxmod.WithConfig(cfg),
	)
	require.NoError(t, p.Init())
	assert.Equal(t, int32(3), p.Pool().Config().MaxConns)

	runAndStop(t, p)
}

func TestPool_WithOtel(t *testing.T) {
	p := pgxmod.New(
		pgxmod.WithOtel(dsn, otelpgx.WithTracerAttributes(semconv.DBSystemNamePostgreSQL)),
	)
	require.NoError(t, p.Init())
	assert.IsType(t, &otelpgx.Tracer{}, p.Pool().Config().ConnConfig.Tracer)

	runAndStop(t, p)
}

func TestPool_ErrFailedOpenPool(t *testing.T) {
	t.Run("WithDSN", func(t *testing.T) {
		p := pgxmod.New(
			pgxmod.WithDSN("not valid dsn"),
		)
		require.ErrorIs(t, p.Init(), pgxmod.ErrFailedOpenPool)
	})

	t.Run("WithOtel", func(t *testing.T) {
		p := pgxmod.New(
			pgxmod.WithOtel("not valid dsn"),
		)
		require.ErrorIs(t, p.Init(), pgxmod.ErrFailedOpenPool)
	})
}

func TestPool_ErrPoolNotSet(t *testing.T) {
	p := pgxmod.New()
	require.ErrorIs(t, p.Init(), pgxmod.ErrPoolNotSet)
}

func TestPool_WithPoolFn_Error(t *testing.T) {
	errFn := errors.New("fn failed")
	p := pgxmod.New(
		pgxmod.WithPoolFn(func() (*pgxpool.Pool, error) { return nil, errFn }),
	)
	require.ErrorIs(t, p.Init(), errFn)
}

func runAndStop(t *testing.T, p *pgxmod.Pool) {
	t.Helper()
	errCh := make(chan error, 1)
	go func() { errCh <- p.Run() }()
	require.NoError(t, p.Stop())
	require.NoError(t, <-errCh)
}
