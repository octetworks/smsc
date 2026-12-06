package http_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/octetworks/smsc/internal/core"

	_ "github.com/octetworks/smsc/internal/module/http"
)

const testEntrypoint = "test.ptc"

var testClient = &http.Client{
	Timeout:   2 * time.Second,
	Transport: &http.Transport{DisableKeepAlives: true},
}

func serverBlock(name, address string, routes ...string) string {
	var builder strings.Builder

	fmt.Fprintf(&builder, "%s, err = http.Server({\"address\": %q});\n", name, address)
	builder.WriteString("if err {\n    return err;\n}\n")

	for _, route := range routes {
		fmt.Fprintf(&builder, "%s.Get(%q, func(request, response) { response.Json({\"route\": %q}); });\n", name, route, route)
	}

	return builder.String()
}

func config(blocks ...string) string {
	return "http = module(\"http\");\n\n" + strings.Join(blocks, "\n")
}

func freeAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	address := listener.Addr().String()
	if err = listener.Close(); err != nil {
		t.Fatal(err)
	}

	return address
}

func newTestCore(t *testing.T, config string) (*core.Core, fstest.MapFS) {
	t.Helper()

	configFS := fstest.MapFS{
		testEntrypoint: &fstest.MapFile{Data: []byte(config)},
	}

	c := core.New(configFS, testEntrypoint)
	if err := c.Load(context.Background()); err != nil {
		t.Fatal(err)
	}

	return c, configFS
}

func writeConfig(configFS fstest.MapFS, config string) {
	configFS[testEntrypoint] = &fstest.MapFile{Data: []byte(config)}
}

func request(url string) (status int, body string, err error) {
	resp, err := testClient.Get(url)
	if err != nil {
		return 0, "", err
	}

	data, readErr := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()

	if readErr != nil {
		return 0, "", readErr
	}

	if closeErr != nil {
		return 0, "", closeErr
	}

	return resp.StatusCode, string(data), nil
}

func expect(t *testing.T, url string, wantStatus int, wantBody string) {
	t.Helper()

	status, body, err := request(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}

	if status != wantStatus {
		t.Fatalf("GET %s returned %d, want %d", url, status, wantStatus)
	}

	if !strings.Contains(body, wantBody) {
		t.Fatalf("GET %s returned body %q, want it to contain %q", url, body, wantBody)
	}
}

func waitStatus(t *testing.T, url string, want int) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		status, _, err := request(url)
		if err == nil && status == want {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("GET %s did not return %d", url, want)
}

func waitClosed(t *testing.T, address string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err != nil {
			return
		}

		if err = connection.Close(); err != nil {
			t.Fatal(err)
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("server %s still accepts connections", address)
}

func closeListener(t *testing.T, listener net.Listener) {
	t.Helper()

	if err := listener.Close(); err != nil {
		t.Errorf("close listener: %v", err)
	}
}

func TestServerLifecycle(t *testing.T) {
	addressA := freeAddress(t)
	addressB := freeAddress(t)

	c, configFS := newTestCore(t, config(
		serverBlock("a", addressA, "/one"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitStatus(t, "http://"+addressA+"/one", http.StatusOK)
	expect(t, "http://"+addressA+"/one", http.StatusOK, "/one")

	writeConfig(configFS, config(
		serverBlock("a", addressA, "/one"),
		serverBlock("b", addressB, "/two"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	expect(t, "http://"+addressA+"/one", http.StatusOK, "/one")
	waitStatus(t, "http://"+addressB+"/two", http.StatusOK)
	expect(t, "http://"+addressB+"/two", http.StatusOK, "/two")

	writeConfig(configFS, config(
		serverBlock("a", addressA, "/one", "/three"),
		serverBlock("b", addressB, "/two"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	expect(t, "http://"+addressA+"/one", http.StatusOK, "/one")
	expect(t, "http://"+addressA+"/three", http.StatusOK, "/three")

	writeConfig(configFS, config(
		serverBlock("a", addressA, "/one"),
		serverBlock("b", addressB, "/two"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	expect(t, "http://"+addressA+"/one", http.StatusOK, "/one")
	expect(t, "http://"+addressA+"/three", http.StatusNotFound, "")

	writeConfig(configFS, config(
		serverBlock("b", addressB, "/two"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	expect(t, "http://"+addressB+"/two", http.StatusOK, "/two")
	waitClosed(t, addressA)

	c.Shutdown()
	waitClosed(t, addressB)
}

func TestDuplicateAddress(t *testing.T) {
	address := freeAddress(t)

	c, _ := newTestCore(t, config(
		serverBlock("first", address, "/one"),
		serverBlock("second", address, "/two"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitStatus(t, "http://"+address+"/one", http.StatusOK)
	expect(t, "http://"+address+"/one", http.StatusOK, "/one")
	expect(t, "http://"+address+"/two", http.StatusOK, "/two")

	c.Shutdown()
	waitClosed(t, address)
}

func TestConfigureFailureKeepsLive(t *testing.T) {
	address := freeAddress(t)

	c, configFS := newTestCore(t, config(
		serverBlock("a", address, "/one"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitStatus(t, "http://"+address+"/one", http.StatusOK)

	occupier, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	defer closeListener(t, occupier)

	writeConfig(configFS, config(
		serverBlock("a", address, "/one"),
		serverBlock("bad", occupier.Addr().String(), "/bad"),
	))

	if err := c.Configure(); err == nil {
		t.Fatal("Configure returned no error for an occupied address")
	}

	expect(t, "http://"+address+"/one", http.StatusOK, "/one")
	expect(t, "http://"+address+"/bad", http.StatusNotFound, "")

	writeConfig(configFS, config(
		serverBlock("a", address, "/one", "/after"),
	))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	expect(t, "http://"+address+"/after", http.StatusOK, "/after")

	c.Shutdown()
	waitClosed(t, address)
}
