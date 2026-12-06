package sdk

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/octetworks/particle"
)

var registry = make(map[string]Builder)

// Module is the public contract a host module implements. Members returned by
// Lookup are exposed to the configuration script.
type Module interface {
	particle.Module
}

// Configurable is implemented by modules that separate configuration into
// staging, commit and abort phases.
type Configurable interface {
	Configure() error
	Apply()
	Rollback()
}

// Closer is implemented by modules that hold resources.
type Closer interface {
	Close()
}

type Builder func(ctx context.Context) Module

func Register(name string, builder Builder) {
	if _, ok := registry[name]; ok {
		panic(fmt.Sprintf("sdk: module %s is already registered", name))
	}

	registry[name] = builder
}

func Build(ctx context.Context, name string) (Module, error) {
	builder, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("sdk: module %s is not registered", name)
	}

	return builder(ctx), nil
}

func ModuleCount() int {
	return len(registry)
}

func Modules() []string {
	return slices.Sorted(maps.Keys(registry))
}
