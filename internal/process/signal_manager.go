package process

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

type SignalManager struct {
	mtx      *sync.Mutex
	ctx      context.Context
	ch       chan os.Signal
	handlers map[os.Signal]func()
	done     chan struct{}
}

func (m *SignalManager) getHandler(sig os.Signal) (func(), bool) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	if handler, ok := m.handlers[sig]; ok {
		return handler, true
	}

	return nil, false
}

func (m *SignalManager) setHandler(sig os.Signal, handler func()) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	m.handlers[sig] = handler
}

func (m *SignalManager) handle() {
	defer close(m.done)

	for {
		select {
		case <-m.ctx.Done():
			signal.Stop(m.ch)
			return
		case sig := <-m.ch:
			if handler, ok := m.getHandler(sig); ok {
				handler()
			}
		}
	}
}

func (m *SignalManager) On(sig os.Signal, handler func()) {
	if sig == syscall.SIGINT || sig == syscall.SIGTERM {
		return
	}

	m.setHandler(sig, handler)

	signal.Notify(m.ch, sig)
}
