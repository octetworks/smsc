package smpp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/sync/semaphore"
)

type serverSettings struct {
	backlog        int64
	backlogTimeout time.Duration
}

type Server struct {
	lis      *net.TCPListener
	sem      *semaphore.Weighted
	started  bool
	settings *serverSettings
}

func (s *Server) listen(network string, laddr *net.TCPAddr) error {
	tcpListener, err := net.ListenTCP(network, laddr)
	if err != nil {
		return fmt.Errorf("listen tcp: %w", err)
	}

	s.lis = tcpListener

	return nil
}

func (s *Server) onConn(addr string) error {
	return nil
}

func (s *Server) backlog(ctx context.Context, conn *net.TCPConn) error {
	ctx, cancel := context.WithTimeout(ctx, s.settings.backlogTimeout)
	defer cancel()

	if err := s.sem.Acquire(ctx, 1); err != nil {
		return fmt.Errorf("acquire backlog for connection %s: %w", conn.RemoteAddr(), err)
	}

	defer s.sem.Release(1)

	handler := connectionHandler{
		conn:   conn,
		onConn: s.onConn,
	}

	go handler.handle(ctx)

	return nil
}

func (s *Server) run(ctx context.Context) error {
	if s.started {
		return fmt.Errorf("server is already started")
	}

	s.started = true

	for {
		conn, err := s.lis.AcceptTCP()
		if errors.Is(err, net.ErrClosed) {
			return fmt.Errorf("smpp server closed: %w", err)
		}
		if err != nil {
			log.Error().Err(err).Msg("accept connection failed")
			continue
		}

		if err = s.backlog(ctx, conn); err != nil {
			log.Error().Err(err).Msg("backlog failed")
			continue
		}
	}
}

func (s *Server) close() error {
	if err := s.lis.Close(); err != nil {
		return fmt.Errorf("close tcp listener: %w", err)
	}

	s.started = false

	return nil
}
