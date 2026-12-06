package smpp

import (
	"context"
	"net"
	"time"

	"github.com/octetworks/smpp"
	"github.com/rs/zerolog/log"
)

type connectionHandlerSettings struct {
	keepAlive        bool
	keepAliveTimeout time.Duration
	noDelay          bool
	readBufferSize   int
	writeBufferSize  int
	authTimeout      time.Duration
}

type connectionHandler struct {
	conn           *net.TCPConn
	onConn         func(addr string) error
	onBind         func(addr string, mode uint32, body *smpp.BindBody) uint32
	onBindFail     func(addr string, mode uint32, body *smpp.BindBody)
	onSessionStart func(addr string, mode uint32, body *smpp.BindBody)
	settings       *connectionHandlerSettings
}

func (c *connectionHandler) handle(ctx context.Context) {
	addr := c.conn.RemoteAddr().String()

	if err := c.onConn(addr); err != nil {
		log.Debug().Err(err).Str("addr", addr).Msg("onConnection callback error")
		return
	}

	if err := c.conn.SetKeepAlive(c.settings.keepAlive); err != nil {
		log.Error().Err(err).Str("addr", addr).Msg("failed to set keep alive")
		return
	}

	if err := c.conn.SetKeepAlivePeriod(c.settings.keepAliveTimeout); err != nil {
		log.Error().Err(err).Str("addr", addr).Msg("failed to set keep alive period")
		return
	}

	if err := c.conn.SetNoDelay(c.settings.noDelay); err != nil {
		log.Error().Err(err).Str("addr", addr).Msg("failed to set no delay")
		return
	}

	if err := c.conn.SetReadBuffer(c.settings.readBufferSize); err != nil {
		log.Error().Err(err).Str("addr", addr).Msg("failed to set read buffer")
		return
	}

	if err := c.conn.SetWriteBuffer(c.settings.writeBufferSize); err != nil {
		log.Error().Err(err).Str("addr", addr).Msg("failed to set write buffer")
		return
	}

	authorizer := connectionAuthorizer{
		addr:       addr,
		conn:       c.conn,
		onBind:     c.onBind,
		onBindFail: c.onBindFail,
		settings: &connectionAuthorizerSettings{
			readTimeout:  c.settings.authTimeout,
			writeTimeout: c.settings.authTimeout,
		},
	}

	auth, err := authorizer.authorize()
	if err != nil {
		log.Error().
			Err(err).
			Str("addr", addr).
			Msg("failed to authorize connection")
		return
	}

	session := sessionHandler{
		conn: c.conn,
		auth: auth,
	}

	session.run(ctx)
}
