package http

import (
	"context"
	"fmt"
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
			return []any{fmt.Errorf("%s: Server expects a config map", Name)}, nil
		}

		config, ok := args[0].(map[string]any)
		if !ok {
			return []any{fmt.Errorf("%s: Server expects a config map, got %T", Name, args[0])}, nil
		}

		address, ok := config["address"].(string)
		if !ok {
			return []any{fmt.Errorf("%s: Server address must be a string, got %T", Name, config["address"])}, nil
		}

		return []any{m.server(address)}, nil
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

// Init applies the staged configuration: stops removed servers, publishes the
// staged routes and starts added servers.
func (m *Module) Init() error {
	added, removed := m.compare()

	for _, server := range removed {
		if err := server.close(); err != nil {
			return err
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

		if err := server.start(); err != nil {
			return err
		}
	}

	m.stage = sdk.NewStateMap[*Server]()

	return nil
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
