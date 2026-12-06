package process

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"sync"
	"syscall"

	"github.com/rs/zerolog/log"
)

type Runner func(ctx context.Context, sigMan *SignalManager) ExitCode

type process struct {
	ctx    context.Context
	cancel context.CancelFunc
	sigMan *SignalManager
	code   ExitCode
}

func (p *process) recoverPanic() {
	recovered := recover()
	if recovered == nil {
		return
	}

	log.Error().
		Str("panic", fmt.Sprint(recovered)).
		Bytes("stack", debug.Stack()).
		Msg("process panic")

	p.code = ExitSoftware
}

func (p *process) stop() {
	p.cancel()
	<-p.sigMan.done
}

func (p *process) run(runner Runner) {
	defer p.recoverPanic()
	defer p.stop()

	go p.sigMan.handle()

	p.code = runner(p.ctx, p.sigMan)
}

func Run(runner Runner) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	p := &process{
		ctx:    ctx,
		cancel: cancel,
		sigMan: &SignalManager{
			mtx:      &sync.Mutex{},
			ctx:      ctx,
			ch:       make(chan os.Signal, 1),
			handlers: make(map[os.Signal]func()),
			done:     make(chan struct{}),
		},
		code: ExitOK,
	}

	p.run(runner)

	log.Info().Msgf("process exit with code %s", p.code.String())

	os.Exit(p.code.Code())
}
