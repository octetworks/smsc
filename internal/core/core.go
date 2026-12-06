package core

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/octetworks/particle"
	"github.com/rs/zerolog/log"

	"github.com/octetworks/smsc/sdk"
)

type Core struct {
	compiler   *particle.Compiler
	configFS   fs.FS
	entrypoint string
	modules    []sdk.Module
	reload     chan bool
	ready      bool
}

func New(configFS fs.FS, entrypoint string) *Core {
	return &Core{
		compiler:   particle.NewCompiler(),
		configFS:   configFS,
		entrypoint: entrypoint,
		modules:    make([]sdk.Module, 0, sdk.ModuleCount()),
		reload:     make(chan bool, 1),
		ready:      false,
	}
}

func (c *Core) Load(ctx context.Context) error {
	for _, name := range sdk.Modules() {
		module, err := sdk.Build(ctx, name)
		if err != nil {
			return fmt.Errorf("load core module failed %s: %w", name, err)
		}

		if err = c.compiler.RegisterModule(module); err != nil {
			return fmt.Errorf("register core module failed %s: %w", module.Name(), err)
		}

		c.modules = append(c.modules, module)
	}

	return nil
}

func (c *Core) Configure() error {
	c.ready = false

	program, err := c.compiler.Compile(c.configFS, c.entrypoint)
	if err != nil {
		return fmt.Errorf("compile core config failed: %w", err)
	}

	if err = program.Configure(); err != nil {
		return fmt.Errorf("core configure failed: %w", err)
	}

	for _, module := range c.modules {
		if initializer, ok := module.(sdk.Initializer); ok {
			if err = initializer.Init(); err != nil {
				return fmt.Errorf("core module %q init failed: %w", module.Name(), err)
			}
		}
	}

	c.ready = true

	return nil
}

func (c *Core) Run(ctx context.Context) error {
	if !c.ready {
		return fmt.Errorf("core not ready")
	}

	for {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				return nil
			}

			return ctx.Err()
		case <-c.reload:
			if err := c.Configure(); err != nil {
				log.Error().Err(err).Msg("core reload failed, no changes made")
			}
		}
	}
}

func (c *Core) Reload() {
	c.reload <- true
}

func (c *Core) Shutdown() {
	c.ready = false
	for _, module := range c.modules {
		if closer, ok := module.(sdk.Closer); ok {
			closer.Close()
		}
	}
}
