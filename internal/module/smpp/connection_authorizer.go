package smpp

import (
	"fmt"
	"io"
	"net"
	"slices"
	"time"

	"github.com/octetworks/smpp"
)

// maxBindLength is the biggest valid bind frame: 16-byte header, 82-byte
// mandatory body and the 5-byte sc_interface_version TLV.
const maxBindLength = 103

var bindRespStatuses = []uint32{
	smpp.EsmeROK,
	smpp.EsmeRInvBndSts,
	smpp.EsmeRAlyBnd,
	smpp.EsmeRSysErr,
	smpp.EsmeRBindFail,
	smpp.EsmeRInvPaswd,
	smpp.EsmeRInvSysID,
	smpp.EsmeRInvSysTyp,
	smpp.EsmeRUnknownErr,
}

type connectionAuthorizerSettings struct {
	readTimeout  time.Duration
	writeTimeout time.Duration
}

type authorization struct {
	addr string
	mode uint32
	auth *smpp.BindBody
}

type connectionAuthorizer struct {
	addr       string
	conn       *net.TCPConn
	onBind     func(addr string, mode uint32, body *smpp.BindBody) uint32
	onBindFail func(addr string, mode uint32, body *smpp.BindBody)
	settings   *connectionAuthorizerSettings
}

func (a *connectionAuthorizer) callOnBind(mode uint32, body *smpp.BindBody) uint32 {
	if a.onBind == nil {
		return smpp.EsmeRSysErr
	}

	code := a.onBind(a.addr, mode, body)

	if !slices.Contains(bindRespStatuses, code) {
		return smpp.EsmeRSysErr
	}

	return code
}

func (a *connectionAuthorizer) authorize() (*authorization, error) {
	if err := a.conn.SetReadDeadline(time.Now().Add(a.settings.readTimeout)); err != nil {
		return nil, fmt.Errorf("cannot set read deadline: %w", err)
	}

	encoder := smpp.NewEncoder(smpp.V34)
	decoder := smpp.NewDecoder(smpp.V34)

	reqBuf := make([]byte, smpp.HeaderLength)

	if _, err := io.ReadFull(a.conn, reqBuf); err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	header := new(smpp.Header)

	if err := decoder.DecodeHeader(header, reqBuf); err != nil {
		return nil, fmt.Errorf("failed to decode header: %w", err)
	}

	switch header.CommandID {
	case smpp.BindReceiver, smpp.BindTransmitter, smpp.BindTransceiver:
	default:
		return nil, fmt.Errorf("unsupported bind command: %d", header.CommandID)
	}

	if header.CommandLength > maxBindLength {
		return nil, fmt.Errorf("bind command too long: %d bytes", header.CommandLength)
	}

	body := make([]byte, int(header.CommandLength)-smpp.HeaderLength)

	if _, err := io.ReadFull(a.conn, body); err != nil {
		return nil, fmt.Errorf("failed to read bind body: %w", err)
	}

	bindBody := new(smpp.BindBody)

	if err := decoder.DecodeBindBody(bindBody, body); err != nil {
		return nil, fmt.Errorf("failed to decode bind body: %w", err)
	}

	var (
		respStatus   = a.callOnBind(header.CommandID, bindBody)
		bindRespBody = smpp.BindRespBody{}
		respBuf      []byte
	)

	switch header.CommandID {
	case smpp.BindReceiver:
		resp := smpp.NewBindReceiverRespPDU(respStatus, header.SequenceNumber, bindRespBody)
		respBuf = make([]byte, resp.Header.CommandLength)
		if err := encoder.EncodeBindReceiverResp(respBuf, resp); err != nil {
			return nil, fmt.Errorf("failed to encode bind resp body: %w", err)
		}
	case smpp.BindTransmitter:
		resp := smpp.NewBindTransmitterRespPDU(respStatus, header.SequenceNumber, bindRespBody)
		respBuf = make([]byte, resp.Header.CommandLength)
		if err := encoder.EncodeBindTransmitterResp(respBuf, resp); err != nil {
			return nil, fmt.Errorf("failed to encode bind resp body: %w", err)
		}
	case smpp.BindTransceiver:
		resp := smpp.NewBindTransceiverRespPDU(respStatus, header.SequenceNumber, bindRespBody)
		respBuf = make([]byte, resp.Header.CommandLength)
		if err := encoder.EncodeBindTransceiverResp(respBuf, resp); err != nil {
			return nil, fmt.Errorf("failed to encode bind resp body: %w", err)
		}
	}

	if err := a.conn.SetWriteDeadline(time.Now().Add(a.settings.writeTimeout)); err != nil {
		return nil, fmt.Errorf("cannot set write deadline: %w", err)
	}

	n, err := a.conn.Write(respBuf)
	if err != nil {
		return nil, fmt.Errorf("failed to write response: %w", err)
	}
	if n != len(respBuf) {
		return nil, fmt.Errorf("failed to write response: got %d, want %d", n, len(respBuf))
	}

	if respStatus != smpp.EsmeROK {
		if a.onBindFail == nil {
			a.onBindFail(a.addr, header.CommandID, bindBody)
		}

		return nil, fmt.Errorf("authorization failed with code: %d", respStatus)
	}

	if err = a.conn.SetReadDeadline(time.Time{}); err != nil {
		return nil, fmt.Errorf("cannot clear read deadline: %w", err)
	}

	if err = a.conn.SetWriteDeadline(time.Time{}); err != nil {
		return nil, fmt.Errorf("cannot clear write deadline: %w", err)
	}

	return &authorization{
		addr: a.addr,
		mode: header.CommandID,
		auth: bindBody,
	}, nil
}
