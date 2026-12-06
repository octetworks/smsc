package http

import (
	"fmt"
	"net"
	"sync/atomic"

	"github.com/fasthttp/router"
	"github.com/octetworks/particle"
	"github.com/rs/zerolog/log"
	"github.com/valyala/fasthttp"
)

type Server struct {
	address  string
	stage    *router.Router
	live     *atomic.Pointer[router.Router]
	listener net.Listener
	server   *fasthttp.Server
	started  bool
}

func (s *Server) serveRequest(ctx *fasthttp.RequestCtx, callback particle.Callable) {
	request := &requestObject{ctx: ctx}
	resp := &response{ctx: ctx}

	if _, err := callback.Call(request, resp); err != nil {
		log.Error().Err(err).Str("module", Name).Msg("http callback error")
		resp.writeError(fasthttp.StatusInternalServerError, "internal server error")

		return
	}

	if !resp.written {
		resp.writeError(fasthttp.StatusInternalServerError, "empty response")
	}
}

func (s *Server) route(method, path string, callback particle.Callable) error {
	s.stage.Handle(method, path, func(ctx *fasthttp.RequestCtx) {
		s.serveRequest(ctx, callback)
	})

	return nil
}

func (s *Server) routeArgs(method string, args []any) error {
	if len(args) < 2 {
		return fmt.Errorf("%s: %s expects a path and a callback", Name, method)
	}

	path, ok := args[0].(string)
	if !ok {
		return fmt.Errorf("%s: %s expects a string path, got %T", Name, method, args[0])
	}

	callback, ok := args[1].(particle.Callable)
	if !ok {
		return fmt.Errorf("%s: %s expects a callback, got %T", Name, method, args[1])
	}

	return s.route(method, path, callback)
}

func (s *Server) handle(ctx *fasthttp.RequestCtx) {
	s.live.Load().Handler(ctx)
}

func (s *Server) serve(listener net.Listener) {
	if err := s.server.Serve(listener); err != nil {
		log.Error().Err(err).Str("module", Name).Msg("http server error")
	}
}

func (s *Server) discard() error {
	if s.listener == nil {
		return nil
	}

	if err := s.listener.Close(); err != nil {
		return fmt.Errorf("%s: could not close listener on %s: %w", Name, s.address, err)
	}

	s.listener = nil

	return nil
}

func (s *Server) close() error {
	if err := s.discard(); err != nil {
		return err
	}

	if !s.started {
		return nil
	}

	if err := s.server.Shutdown(); err != nil {
		return fmt.Errorf("%s: could not stop server: %w", Name, err)
	}

	s.started = false

	return nil
}

func (s *Server) onFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 3 {
			return []any{fmt.Errorf("%s: On expects a method, a path and a callback", Name)}, nil
		}

		method, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: On expects a string method, got %T", Name, args[0])}, nil
		}

		path, ok := args[1].(string)
		if !ok {
			return []any{fmt.Errorf("%s: On expects a string path, got %T", Name, args[1])}, nil
		}

		callback, ok := args[2].(particle.Callable)
		if !ok {
			return []any{fmt.Errorf("%s: On expects a callback, got %T", Name, args[2])}, nil
		}

		return []any{s.route(method, path, callback)}, nil
	}
}

func (s *Server) routeFunc(method string) particle.HostFunc {
	return func(args ...any) ([]any, error) {
		return []any{s.routeArgs(method, args)}, nil
	}
}

func (s *Server) Lookup(name string) (any, bool) {
	switch name {
	case "On":
		return s.onFunc(), true
	case "Get":
		return s.routeFunc(fasthttp.MethodGet), true
	case "Post":
		return s.routeFunc(fasthttp.MethodPost), true
	case "Put":
		return s.routeFunc(fasthttp.MethodPut), true
	case "Patch":
		return s.routeFunc(fasthttp.MethodPatch), true
	case "Delete":
		return s.routeFunc(fasthttp.MethodDelete), true
	case "Address":
		return s.address, true
	default:
		return nil, false
	}
}
