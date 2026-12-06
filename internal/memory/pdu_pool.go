package memory

import (
	"github.com/octetworks/smpp"
)

// pduTypeCount is the number of SMPP command types the pool keeps pools for.
const pduTypeCount = 33

// PDUPool keeps one typed pool per SMPP command id. Every command id belongs
// to exactly one PDU type, so the id selects both the pool and the type.
type PDUPool struct {
	pools map[uint32]any
}

func NewPDUPool() *PDUPool {
	p := &PDUPool{
		pools: make(map[uint32]any, pduTypeCount),
	}

	p.pools[smpp.AlertNotification] = NewGenericPool(
		func() *smpp.AlertNotificationPDU {
			return smpp.NewAlertNotificationPDU(0, 0, smpp.AlertNotificationBody{})
		},
	)
	p.pools[smpp.BindReceiver] = NewGenericPool(
		func() *smpp.BindReceiverPDU {
			return smpp.NewBindReceiverPDU(0, 0, smpp.BindBody{})
		},
	)
	p.pools[smpp.BindReceiverResp] = NewGenericPool(
		func() *smpp.BindReceiverRespPDU {
			return smpp.NewBindReceiverRespPDU(0, 0, smpp.BindRespBody{})
		},
	)
	p.pools[smpp.BindTransceiver] = NewGenericPool(
		func() *smpp.BindTransceiverPDU {
			return smpp.NewBindTransceiverPDU(0, 0, smpp.BindBody{})
		},
	)
	p.pools[smpp.BindTransceiverResp] = NewGenericPool(
		func() *smpp.BindTransceiverRespPDU {
			return smpp.NewBindTransceiverRespPDU(0, 0, smpp.BindRespBody{})
		},
	)
	p.pools[smpp.BindTransmitter] = NewGenericPool(
		func() *smpp.BindTransmitterPDU {
			return smpp.NewBindTransmitterPDU(0, 0, smpp.BindBody{})
		},
	)
	p.pools[smpp.BindTransmitterResp] = NewGenericPool(
		func() *smpp.BindTransmitterRespPDU {
			return smpp.NewBindTransmitterRespPDU(0, 0, smpp.BindRespBody{})
		},
	)
	p.pools[smpp.BroadcastSm] = NewGenericPool(
		func() *smpp.BroadcastSmPDU {
			return smpp.NewBroadcastSmPDU(0, 0, smpp.BroadcastSmBody{})
		},
	)
	p.pools[smpp.BroadcastSmResp] = NewGenericPool(
		func() *smpp.BroadcastSmRespPDU {
			return smpp.NewBroadcastSmRespPDU(0, 0, smpp.BroadcastSmRespBody{})
		},
	)
	p.pools[smpp.CancelBroadcastSm] = NewGenericPool(
		func() *smpp.CancelBroadcastSmPDU {
			return smpp.NewCancelBroadcastSmPDU(0, 0, smpp.CancelBroadcastSmBody{})
		},
	)
	p.pools[smpp.CancelBroadcastSmResp] = NewGenericPool(
		func() *smpp.CancelBroadcastSmRespPDU {
			return smpp.NewCancelBroadcastSmRespPDU(0, 0, smpp.CancelBroadcastSmRespBody{})
		},
	)
	p.pools[smpp.CancelSm] = NewGenericPool(
		func() *smpp.CancelSmPDU {
			return smpp.NewCancelSmPDU(0, 0, smpp.CancelSmBody{})
		},
	)
	p.pools[smpp.CancelSmResp] = NewGenericPool(
		func() *smpp.CancelSmRespPDU {
			return smpp.NewCancelSmRespPDU(0, 0, smpp.CancelSmRespBody{})
		},
	)
	p.pools[smpp.DataSm] = NewGenericPool(
		func() *smpp.DataSmPDU {
			return smpp.NewDataSmPDU(0, 0, smpp.DataSmBody{})
		},
	)
	p.pools[smpp.DataSmResp] = NewGenericPool(
		func() *smpp.DataSmRespPDU {
			return smpp.NewDataSmRespPDU(0, 0, smpp.DataSmRespBody{})
		},
	)
	p.pools[smpp.DeliverSm] = NewGenericPool(
		func() *smpp.DeliverSmPDU {
			return smpp.NewDeliverSmPDU(0, 0, smpp.DeliverSmBody{})
		},
	)
	p.pools[smpp.DeliverSmResp] = NewGenericPool(
		func() *smpp.DeliverSmRespPDU {
			return smpp.NewDeliverSmRespPDU(0, 0, smpp.DeliverSmRespBody{})
		},
	)
	p.pools[smpp.EnquireLink] = NewGenericPool(
		func() *smpp.EnquireLinkPDU {
			return smpp.NewEnquireLinkPDU(0, 0, smpp.EnquireLinkBody{})
		},
	)
	p.pools[smpp.EnquireLinkResp] = NewGenericPool(
		func() *smpp.EnquireLinkRespPDU {
			return smpp.NewEnquireLinkRespPDU(0, 0, smpp.EnquireLinkRespBody{})
		},
	)
	p.pools[smpp.GenericNack] = NewGenericPool(
		func() *smpp.GenericNackPDU {
			return smpp.NewGenericNackPDU(0, 0, smpp.GenericNackBody{})
		},
	)
	p.pools[smpp.Outbind] = NewGenericPool(
		func() *smpp.OutbindPDU {
			return smpp.NewOutbindPDU(0, 0, smpp.OutbindBody{})
		},
	)
	p.pools[smpp.QueryBroadcastSm] = NewGenericPool(
		func() *smpp.QueryBroadcastSmPDU {
			return smpp.NewQueryBroadcastSmPDU(0, 0, smpp.QueryBroadcastSmBody{})
		},
	)
	p.pools[smpp.QueryBroadcastSmResp] = NewGenericPool(
		func() *smpp.QueryBroadcastSmRespPDU {
			return smpp.NewQueryBroadcastSmRespPDU(0, 0, smpp.QueryBroadcastSmRespBody{})
		},
	)
	p.pools[smpp.QuerySm] = NewGenericPool(
		func() *smpp.QuerySmPDU {
			return smpp.NewQuerySmPDU(0, 0, smpp.QuerySmBody{})
		},
	)
	p.pools[smpp.QuerySmResp] = NewGenericPool(
		func() *smpp.QuerySmRespPDU {
			return smpp.NewQuerySmRespPDU(0, 0, smpp.QuerySmRespBody{})
		},
	)
	p.pools[smpp.ReplaceSm] = NewGenericPool(
		func() *smpp.ReplaceSmPDU {
			return smpp.NewReplaceSmPDU(0, 0, smpp.ReplaceSmBody{})
		},
	)
	p.pools[smpp.ReplaceSmResp] = NewGenericPool(
		func() *smpp.ReplaceSmRespPDU {
			return smpp.NewReplaceSmRespPDU(0, 0, smpp.ReplaceSmRespBody{})
		},
	)
	p.pools[smpp.SubmitMulti] = NewGenericPool(
		func() *smpp.SubmitMultiPDU {
			return smpp.NewSubmitMultiPDU(0, 0, smpp.SubmitMultiBody{})
		},
	)
	p.pools[smpp.SubmitMultiResp] = NewGenericPool(
		func() *smpp.SubmitMultiRespPDU {
			return smpp.NewSubmitMultiRespPDU(0, 0, smpp.SubmitMultiRespBody{})
		},
	)
	p.pools[smpp.SubmitSm] = NewGenericPool(
		func() *smpp.SubmitSmPDU {
			return smpp.NewSubmitSmPDU(0, 0, smpp.SubmitSmBody{})
		},
	)
	p.pools[smpp.SubmitSmResp] = NewGenericPool(
		func() *smpp.SubmitSmRespPDU {
			return smpp.NewSubmitSmRespPDU(0, 0, smpp.SubmitSmRespBody{})
		},
	)
	p.pools[smpp.Unbind] = NewGenericPool(
		func() *smpp.UnbindPDU {
			return smpp.NewUnbindPDU(0, 0, smpp.UnbindBody{})
		},
	)
	p.pools[smpp.UnbindResp] = NewGenericPool(
		func() *smpp.UnbindRespPDU {
			return smpp.NewUnbindRespPDU(0, 0, smpp.UnbindRespBody{})
		},
	)

	return p
}

// Get returns a PDU of type T for the given command id, initialized by the SMPP
// constructor, either from the pool of that command id or freshly allocated.
// Ids without a pool are not pooled.
func (p *PDUPool) Get[T any](commandID uint32) *T {
	if pool, ok := p.pools[commandID].(*GenericPool[T]); ok {
		return pool.Get()
	}

	return new(T)
}

// Put resets the PDU to the constructor state and stores it into the pool of
// the given command id. PDUs of an id without a pool, or of an id of another
// PDU type, are dropped.
func (p *PDUPool) Put[T any](commandID uint32, pdu *T) {
	if pool, ok := p.pools[commandID].(*GenericPool[T]); ok {
		pool.Put(pdu)
	}
}
