// Package pgxmod wraps https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool as a module.
package pgxmod

import (
	"context"
	"fmt"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
)

const ID = "pgxmod"

const (
	ErrPoolNotSet     = errStr("pool not set")
	ErrFailedOpenPool = errStr("failed to open pool")
)

type errStr string

func (e errStr) Error() string { return string(e) }

type Pool struct {
	pool *pgxpool.Pool
	done chan struct{}
	opts []Opt
}

// New creates new pgx module with given options.
func New(opts ...Opt) *Pool {
	return &Pool{opts: opts}
}

func (p *Pool) Init() error {
	p.done = make(chan struct{})
	for _, opt := range p.opts {
		if err := opt(p); err != nil {
			return fmt.Errorf("failed to apply option: %w", err)
		}
	}

	if p.pool == nil {
		return ErrPoolNotSet
	}

	return nil
}

func (p *Pool) Run() error {
	<-p.done
	return nil
}

// Stop closes the pool. It blocks until all acquired connections are released.
func (p *Pool) Stop() error {
	defer close(p.done)
	p.pool.Close()
	return nil
}

func (p *Pool) ID() string { return ID }

// Pool returns the underlying *pgxpool.Pool. Only valid after Init has run.
func (p *Pool) Pool() *pgxpool.Pool { return p.pool }

type Opt func(*Pool) error

// WithDSN creates a *pgxpool.Pool from the given connection string.
func WithDSN(dsn string) Opt {
	return WithPoolFn(func() (*pgxpool.Pool, error) {
		cfg, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrFailedOpenPool, err)
		}
		return newPool(cfg)
	})
}

// WithConfig creates a *pgxpool.Pool from the given config.
// Config must have been created by [pgxpool.ParseConfig].
func WithConfig(cfg *pgxpool.Config) Opt {
	return WithPoolFn(func() (*pgxpool.Pool, error) {
		return newPool(cfg)
	})
}

// WithPool sets *pgxpool.Pool for module.
func WithPool(pool *pgxpool.Pool) Opt {
	return WithPoolFn(func() (*pgxpool.Pool, error) {
		return pool, nil
	})
}

// WithPoolFn sets *pgxpool.Pool using value returned from fn.
func WithPoolFn(fn func() (*pgxpool.Pool, error)) Opt {
	return func(p *Pool) error {
		pool, err := fn()
		if err != nil {
			return err
		}
		p.pool = pool
		return nil
	}
}

// WithOtel creates *pgxpool.Pool and instruments it with OpenTelemetry.
func WithOtel(dsn string, opts ...otelpgx.Option) Opt {
	return WithPoolFn(func() (*pgxpool.Pool, error) {
		cfg, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrFailedOpenPool, err)
		}
		cfg.ConnConfig.Tracer = otelpgx.NewTracer(opts...)

		pool, err := newPool(cfg)
		if err != nil {
			return nil, err
		}

		if err := otelpgx.RecordStats(pool); err != nil {
			pool.Close()
			return nil, err
		}

		return pool, nil
	})
}

func newPool(cfg *pgxpool.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailedOpenPool, err)
	}
	return pool, nil
}
