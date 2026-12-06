package json

import (
	"context"
	"fmt"

	"github.com/bytedance/sonic"
	"github.com/octetworks/particle"

	"github.com/octetworks/smsc/sdk"
)

const Name = "json"

type Module struct{}

func New() *Module {
	return &Module{}
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) decodeFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{nil, fmt.Errorf("%s: Decode expects a string", Name)}, nil
		}

		text, ok := args[0].(string)
		if !ok {
			return []any{nil, fmt.Errorf("%s: Decode expects a string, got %T", Name, args[0])}, nil
		}

		var value any
		if err := sonic.Unmarshal([]byte(text), &value); err != nil {
			return []any{nil, err}, nil
		}

		return []any{value, nil}, nil
	}
}

func (m *Module) encodeFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{nil, fmt.Errorf("%s: Encode expects a value", Name)}, nil
		}

		data, err := sonic.Marshal(args[0])
		if err != nil {
			return []any{nil, err}, nil
		}

		return []any{string(data), nil}, nil
	}
}

func (m *Module) Lookup(name string) (any, bool) {
	switch name {
	case "Decode":
		return m.decodeFunc(), true
	case "Encode":
		return m.encodeFunc(), true
	default:
		return nil, false
	}
}

func init() {
	sdk.Register(Name, func(ctx context.Context) sdk.Module {
		return New()
	})
}
