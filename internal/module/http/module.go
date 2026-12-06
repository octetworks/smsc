package http

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"

	"github.com/fasthttp/router"
	"github.com/octetworks/particle"
	"github.com/rs/zerolog/log"
	"github.com/valyala/fasthttp"

	"github.com/octetworks/smsc/sdk"
)

const Name = "http"

type Module struct {
	stage *sdk.StateMap[*Server]
	live  *sdk.StateMap[*Server]
}

func New() *Module {
	return &Module{
		stage: sdk.NewStateMap[*Server](),
		live:  sdk.NewStateMap[*Server](),
	}
}

func (m *Module) server(address string) *Server {
	if server, ok := m.stage.Load(address); ok {
		return server
	}

	server, ok := m.live.Load(address)
	if !ok {
		server = &Server{
			address: address,
			live:    &atomic.Pointer[router.Router]{},
		}
	}

	server.stage = router.New()

	m.stage.Store(address, server)

	return server
}

func (m *Module) serverFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{nil, fmt.Errorf("%s: Server expects a config map", Name)}, nil
		}

		config, ok := args[0].(map[string]any)
		if !ok {
			return []any{nil, fmt.Errorf("%s: Server expects a config map, got %T", Name, args[0])}, nil
		}

		address, ok := config["address"].(string)
		if !ok {
			return []any{nil, fmt.Errorf("%s: Server address must be a string, got %T", Name, config["address"])}, nil
		}

		return []any{m.server(address), nil}, nil
	}
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) Lookup(name string) (any, bool) {
	switch name {
	case "Server":
		return m.serverFunc(), true
	case "MethodGet":
		return fasthttp.MethodGet, true
	case "MethodPost":
		return fasthttp.MethodPost, true
	case "MethodPut":
		return fasthttp.MethodPut, true
	case "MethodPatch":
		return fasthttp.MethodPatch, true
	case "MethodDelete":
		return fasthttp.MethodDelete, true
	case "StatusOK":
		return int64(fasthttp.StatusOK), true
	case "StatusCreated":
		return int64(fasthttp.StatusCreated), true
	case "StatusAccepted":
		return int64(fasthttp.StatusAccepted), true
	case "StatusNoContent":
		return int64(fasthttp.StatusNoContent), true
	case "StatusBadRequest":
		return int64(fasthttp.StatusBadRequest), true
	case "StatusUnauthorized":
		return int64(fasthttp.StatusUnauthorized), true
	case "StatusForbidden":
		return int64(fasthttp.StatusForbidden), true
	case "StatusNotFound":
		return int64(fasthttp.StatusNotFound), true
	case "StatusConflict":
		return int64(fasthttp.StatusConflict), true
	case "StatusInternalServerError":
		return int64(fasthttp.StatusInternalServerError), true
	default:
		return nil, false
	}
}

func (m *Module) compare() (added, removed []*Server) {
	m.live.Each(func(address string, server *Server) bool {
		if _, ok := m.stage.Load(address); !ok {
			removed = append(removed, server)
		}

		return true
	})

	m.stage.Each(func(_ string, server *Server) bool {
		added = append(added, server)

		return true
	})

	return added, removed
}

// Configure binds listeners for the servers that are not running yet. It does
// not change the live configuration, so a failure keeps the old one intact.
func (m *Module) Configure() error {
	added, _ := m.compare()

	for _, server := range added {
		if server.started {
			continue
		}

		listener, err := net.Listen("tcp", server.address)
		if err != nil {
			return fmt.Errorf("%s: could not listen on %s: %w", Name, server.address, err)
		}

		server.listener = listener
	}

	return nil
}

// Apply publishes the staged configuration and starts the prepared listeners.
func (m *Module) Apply() {
	added, removed := m.compare()

	for _, server := range removed {
		if err := server.close(); err != nil {
			log.Error().Err(err).Str("module", Name).Msg("could not close server")
			continue
		}

		m.live.Delete(server.address)
	}

	for _, server := range added {
		server.live.Store(server.stage)
		server.stage = nil
		m.live.Store(server.address, server)

		if server.started {
			continue
		}

		server.server = &fasthttp.Server{Handler: server.handle}
		server.started = true

		listener := server.listener
		server.listener = nil

		go server.serve(listener)
	}

	m.stage = sdk.NewStateMap[*Server]()
}

// Rollback releases the listeners prepared by Configure and discards the staged
// configuration. Servers that are already running are not touched.
func (m *Module) Rollback() {
	m.stage.Each(func(_ string, server *Server) bool {
		if err := server.discard(); err != nil {
			log.Error().Err(err).Str("module", Name).Msg("could not discard listener")
		}

		return true
	})

	m.stage = sdk.NewStateMap[*Server]()
}

func (m *Module) Close() {
	m.live.Each(func(_ string, server *Server) bool {
		if err := server.close(); err != nil {
			log.Error().Err(err).Str("module", Name).Msg("could not close server")
		}

		return true
	})

	m.stage.Each(func(_ string, server *Server) bool {
		if err := server.close(); err != nil {
			log.Error().Err(err).Str("module", Name).Msg("could not close server")
		}

		return true
	})
}

func init() {
	sdk.Register(Name, func(ctx context.Context) sdk.Module {
		return New()
	})
}
