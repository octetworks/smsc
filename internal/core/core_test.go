package core

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/octetworks/particle"

	"github.com/octetworks/smsc/sdk"
)

const (
	testModuleName = "test"
	testEntrypoint = "test.ptc"
)

type testModuleState struct {
	mtx            sync.Mutex
	staged         string
	applied        string
	configureFails bool
	configureCalls int
	applyCalls     int
	rollbackCalls  int
	closeCalls     int
}

var testModule = &testModuleState{}

func (m *testModuleState) reset() {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	m.staged = ""
	m.applied = ""
	m.configureFails = false
	m.configureCalls = 0
	m.applyCalls = 0
	m.rollbackCalls = 0
	m.closeCalls = 0
}

func (m *testModuleState) values() (staged, applied string) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	return m.staged, m.applied
}

func (m *testModuleState) counts() (configure, apply, rollback, close int) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	return m.configureCalls, m.applyCalls, m.rollbackCalls, m.closeCalls
}

func (m *testModuleState) stage(args ...any) ([]any, error) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	if len(args) > 0 {
		m.staged, _ = args[0].(string)
	}

	return nil, nil
}

func (m *testModuleState) fail(_ ...any) ([]any, error) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	m.configureFails = true

	return nil, nil
}

func (m *testModuleState) errorValue(_ ...any) ([]any, error) {
	return []any{errors.New("test: script error")}, nil
}

func (m *testModuleState) Name() string {
	return testModuleName
}

func (m *testModuleState) Lookup(name string) (any, bool) {
	switch name {
	case "Stage":
		return particle.HostFunc(m.stage), true
	case "Fail":
		return particle.HostFunc(m.fail), true
	case "Error":
		return particle.HostFunc(m.errorValue), true
	default:
		return nil, false
	}
}

func (m *testModuleState) Configure() error {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	m.configureCalls++

	if m.configureFails {
		m.configureFails = false

		return errors.New("test: configure failed")
	}

	return nil
}

func (m *testModuleState) Apply() {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	m.applyCalls++
	m.applied = m.staged
	m.staged = ""
}

func (m *testModuleState) Rollback() {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	m.rollbackCalls++
	m.staged = ""
}

func (m *testModuleState) Close() {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	m.closeCalls++
}

type testRunner struct {
	core *Core
	done chan error
}

func (r *testRunner) run(ctx context.Context) {
	r.done <- r.core.Run(ctx)
}

func init() {
	sdk.Register(testModuleName, func(context.Context) sdk.Module {
		return testModule
	})
}

func newTestCore(t *testing.T, config string) (*Core, fstest.MapFS) {
	t.Helper()

	testModule.reset()

	configFS := fstest.MapFS{
		testEntrypoint: &fstest.MapFile{Data: []byte(config)},
	}

	c := New(configFS, testEntrypoint)
	if err := c.Load(context.Background()); err != nil {
		t.Fatal(err)
	}

	return c, configFS
}

func writeConfig(configFS fstest.MapFS, config string) {
	configFS[testEntrypoint] = &fstest.MapFile{Data: []byte(config)}
}

func waitApplied(t *testing.T, want string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, applied := testModule.values(); applied == want {
			return
		}

		time.Sleep(time.Millisecond)
	}

	_, applied := testModule.values()
	t.Fatalf("applied value is %q, want %q", applied, want)
}

func TestConfigure(t *testing.T) {
	c, _ := newTestCore(t, `test = module("test");
test.Stage("one");
`)

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	staged, applied := testModule.values()
	if staged != "" || applied != "one" {
		t.Fatalf("staged %q, applied %q, want empty and %q", staged, applied, "one")
	}

	configureCalls, applyCalls, rollbackCalls, closeCalls := testModule.counts()
	if configureCalls != 1 || applyCalls != 1 || rollbackCalls != 0 || closeCalls != 0 {
		t.Fatalf("configure %d, apply %d, rollback %d, close %d, want 1, 1, 0, 0",
			configureCalls, applyCalls, rollbackCalls, closeCalls)
	}

	if !c.ready {
		t.Fatal("core is not ready after Configure")
	}
}

func TestConfigureFailure(t *testing.T) {
	tests := []struct {
		name   string
		config string
	}{
		{
			name: "module",
			config: `test = module("test");
test.Stage("bad");
test.Fail();
`,
		},
		{
			name: "script",
			config: `test = module("test");
test.Stage("bad");
err = test.Error();
if err {
    return err;
}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, configFS := newTestCore(t, `test = module("test");
test.Stage("one");
`)

			if err := c.Configure(); err != nil {
				t.Fatal(err)
			}

			writeConfig(configFS, tt.config)

			if err := c.Configure(); err == nil {
				t.Fatal("Configure returned no error")
			}

			staged, applied := testModule.values()
			if staged != "" {
				t.Fatalf("staged value %q was not discarded", staged)
			}

			if applied != "one" {
				t.Fatalf("applied value is %q, want the previous %q", applied, "one")
			}

			_, applyCalls, rollbackCalls, _ := testModule.counts()
			if applyCalls != 1 {
				t.Fatalf("Apply called %d times, want 1", applyCalls)
			}

			if rollbackCalls != 1 {
				t.Fatalf("Rollback called %d times, want 1", rollbackCalls)
			}
		})
	}
}

func TestReload(t *testing.T) {
	c, configFS := newTestCore(t, `test = module("test");
test.Stage("one");
`)

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	runner := &testRunner{core: c, done: make(chan error, 1)}
	go runner.run(ctx)

	writeConfig(configFS, `test = module("test");
test.Stage("two");
`)
	c.Reload()
	waitApplied(t, "two")

	cancel()

	if err := <-runner.done; err != nil {
		t.Fatalf("Run returned %v", err)
	}
}

func TestReloadFailure(t *testing.T) {
	c, configFS := newTestCore(t, `test = module("test");
test.Stage("one");
`)

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	runner := &testRunner{core: c, done: make(chan error, 1)}
	go runner.run(ctx)

	writeConfig(configFS, `test = module("test");
test.Stage("two");
`)
	c.Reload()
	waitApplied(t, "two")

	writeConfig(configFS, `test = module("test");
test.Stage("bad");
test.Fail();
`)
	c.Reload()

	deadline := time.Now().Add(2 * time.Second)
	for {
		_, _, rollbackCalls, _ := testModule.counts()
		if rollbackCalls >= 1 {
			break
		}

		if time.Now().After(deadline) {
			_, _, rollbackCalls, _ = testModule.counts()
			t.Fatalf("Rollback called %d times, want at least 1", rollbackCalls)
		}

		time.Sleep(time.Millisecond)
	}

	if staged, applied := testModule.values(); staged != "" || applied != "two" {
		t.Fatalf("staged %q, applied %q, want empty and %q", staged, applied, "two")
	}

	writeConfig(configFS, `test = module("test");
test.Stage("three");
`)
	c.Reload()
	waitApplied(t, "three")

	cancel()

	if err := <-runner.done; err != nil {
		t.Fatalf("Run returned %v", err)
	}
}

func TestShutdown(t *testing.T) {
	c, _ := newTestCore(t, `test = module("test");
`)

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	c.Shutdown()

	_, _, _, closeCalls := testModule.counts()
	if closeCalls != 1 {
		t.Fatalf("Close called %d times, want 1", closeCalls)
	}

	if c.ready {
		t.Fatal("core is ready after Shutdown")
	}
}

func TestRunNotReady(t *testing.T) {
	c, _ := newTestCore(t, `test = module("test");
`)

	if err := c.Run(context.Background()); err == nil {
		t.Fatal("Run returned no error for a core that is not ready")
	}
}
