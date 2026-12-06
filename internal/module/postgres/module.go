package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/octetworks/particle"

	"github.com/octetworks/smsc/sdk"
)

const Name = "postgres"

type Module struct {
	ctx   context.Context
	stage *sdk.StateMap[*Connection]
	live  *sdk.StateMap[*Connection]
}

func New(ctx context.Context) *Module {
	return &Module{
		ctx:   ctx,
		stage: sdk.NewStateMap[*Connection](),
		live:  sdk.NewStateMap[*Connection](),
	}
}

func (m *Module) connect(url string) (*Connection, error) {
	connection, ok := m.live.Load(url)
	if !ok {
		connection, ok = m.stage.Load(url)
	}

	if ok {
		m.stage.Store(url, connection)

		return connection, nil
	}

	pool, err := pgxpool.New(m.ctx, url)
	if err != nil {
		return nil, fmt.Errorf("%s: could not connect to database: %w", Name, err)
	}

	connection = &Connection{
		ctx:  m.ctx,
		pool: pool,
	}

	m.stage.Store(url, connection)

	return connection, nil
}

func (m *Module) connectFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{nil, fmt.Errorf("%s: Connect expects a string", Name)}, nil
		}

		url, ok := args[0].(string)
		if !ok {
			return []any{nil, fmt.Errorf("%s: Connect expects a string, got %T", Name, args[0])}, nil
		}

		connection, err := m.connect(url)
		if err != nil {
			return []any{nil, err}, nil
		}

		return []any{connection, nil}, nil
	}
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) Lookup(name string) (any, bool) {
	if name != "Connect" {
		return nil, false
	}

	return m.connectFunc(), true
}

// Init applies the staged configuration: closes connections that are no longer
// configured and publishes the rest.
func (m *Module) Init() error {
	removed := make(map[string]*Connection)

	m.live.Each(func(url string, connection *Connection) bool {
		if _, ok := m.stage.Load(url); !ok {
			removed[url] = connection
		}

		return true
	})

	for url, connection := range removed {
		connection.pool.Close()
		m.live.Delete(url)
	}

	m.stage.Each(func(url string, connection *Connection) bool {
		m.live.Store(url, connection)

		return true
	})

	m.stage = sdk.NewStateMap[*Connection]()

	return nil
}

func (m *Module) Close() {
	m.stage.Each(func(_ string, connection *Connection) bool {
		connection.pool.Close()

		return true
	})

	m.live.Each(func(_ string, connection *Connection) bool {
		connection.pool.Close()

		return true
	})
}

func init() {
	sdk.Register(Name, func(ctx context.Context) sdk.Module {
		return New(ctx)
	})
}
