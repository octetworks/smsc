package smpp

import (
	"context"
	"net"

	"github.com/octetworks/smpp"
	"github.com/rs/zerolog/log"
)

type sessionHandler struct {
	conn           *net.TCPConn
	auth           *authorization
	onSessionStart func(auth *authorization)
	onSubmitSM     func(auth *authorization, message *smpp.SubmitSmBody) uint32
	onDeliverSM    func(auth *authorization, message *smpp.DeliverSmBody) uint32
	onSessionClose func(auth *authorization)
}

func (h *sessionHandler) serveRX(ctx context.Context) error {
	return ctx.Err()
}

func (h *sessionHandler) serveTX(ctx context.Context) error {
	return ctx.Err()
}

func (h *sessionHandler) serveTRX(ctx context.Context) error {
	return ctx.Err()
}

func (h *sessionHandler) run(ctx context.Context) {
	if h.onSessionStart != nil {
		h.onSessionStart(h.auth)
	}

	switch h.auth.mode {
	case smpp.BindReceiver:
		if err := h.serveRX(ctx); err != nil {
			log.Error().Err(err).Msg("failed to serve receiver")
		}
	case smpp.BindTransmitter:
		if err := h.serveTX(ctx); err != nil {
			log.Error().Err(err).Msg("failed to serve transmitter")
		}
	case smpp.BindTransceiver:
		if err := h.serveTRX(ctx); err != nil {
			log.Error().Err(err).Msg("failed to serve transmitter")
		}
	default:
		log.Error().Uint32("mode", h.auth.mode).Msg("unsupported bind mode")
	}
}
