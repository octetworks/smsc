package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/octetworks/smsc/internal/core"

	_ "github.com/octetworks/smsc/internal/module/postgres"
)

const testEntrypoint = "test.ptc"

type testContainer struct {
	container *postgres.PostgresContainer
}

func startPostgres(t *testing.T) *testContainer {
	t.Helper()

	testcontainers.SkipIfProviderIsNotHealthy(t)

	container, err := postgres.Run(context.Background(), "postgres:19",
		postgres.BasicWaitStrategies(),
		postgres.WithDatabase("smsc"),
		postgres.WithUsername("smsc"),
		postgres.WithPassword("smsc"),
	)
	if err != nil {
		t.Fatal(err)
	}

	return &testContainer{container: container}
}

func (c *testContainer) dsn(t *testing.T, application string) string {
	t.Helper()

	dsn, err := c.container.ConnectionString(context.Background(), "sslmode=disable", "application_name="+application)
	if err != nil {
		t.Fatal(err)
	}

	return dsn
}

func (c *testContainer) close(t *testing.T) {
	t.Helper()

	if err := testcontainers.TerminateContainer(c.container); err != nil {
		t.Errorf("terminate postgres: %v", err)
	}
}

func postgresConfig(script string) string {
	return "postgres = module(\"postgres\");\n\n" + script
}

func connectScript(name, dsn string) string {
	return fmt.Sprintf(`%s, err = postgres.Connect(%q);
if err {
    return err;
}

err = %s.Ping();
if err {
    return err;
}
`, name, dsn, name)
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

func newCheckPool(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)

	if err = pool.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}

	return pool
}

func waitConnections(t *testing.T, pool *pgxpool.Pool, application string, want int) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for {
		var count int
		if err := pool.QueryRow(context.Background(),
			"SELECT count(*) FROM pg_stat_activity WHERE application_name = $1", application).Scan(&count); err != nil {
			t.Fatal(err)
		}

		if count == want {
			return
		}

		if time.Now().After(deadline) {
			t.Fatalf("application %q has %d connections, want %d", application, count, want)
		}

		time.Sleep(20 * time.Millisecond)
	}
}

func TestConnectionLifecycle(t *testing.T) {
	container := startPostgres(t)
	defer container.close(t)

	oldDSN := container.dsn(t, "smsc-old")
	newDSN := container.dsn(t, "smsc-new")
	checkPool := newCheckPool(t, container.dsn(t, "smsc-check"))

	c, configFS := newTestCore(t, postgresConfig(connectScript("db", oldDSN)+`
db.Exec("CREATE TABLE e2e (id int)");
db.Exec("INSERT INTO e2e (id) VALUES (1)");
rows, err = db.Query("SELECT id FROM e2e");
if err {
    return err;
}
`))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitConnections(t, checkPool, "smsc-old", 1)

	var count int
	if err := checkPool.QueryRow(context.Background(), "SELECT count(*) FROM e2e").Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("table e2e has %d rows, want 1", count)
	}

	writeConfig(configFS, postgresConfig(connectScript("db", newDSN)))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitConnections(t, checkPool, "smsc-old", 0)
	waitConnections(t, checkPool, "smsc-new", 1)

	writeConfig(configFS, postgresConfig(""))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitConnections(t, checkPool, "smsc-new", 0)

	c.Shutdown()
}

func TestRollbackClosesStagedConnection(t *testing.T) {
	container := startPostgres(t)
	defer container.close(t)

	oldDSN := container.dsn(t, "smsc-old")
	stagedDSN := container.dsn(t, "smsc-staged")
	checkPool := newCheckPool(t, container.dsn(t, "smsc-check"))

	c, configFS := newTestCore(t, postgresConfig(connectScript("db", oldDSN)))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitConnections(t, checkPool, "smsc-old", 1)

	writeConfig(configFS, postgresConfig(connectScript("staged", stagedDSN)+`
rows, err = staged.Query("SELECT * FROM missing_table");
if err {
    return err;
}
`))

	if err := c.Configure(); err == nil {
		t.Fatal("Configure returned no error for a failing query")
	}

	waitConnections(t, checkPool, "smsc-staged", 0)
	waitConnections(t, checkPool, "smsc-old", 1)

	writeConfig(configFS, postgresConfig(connectScript("db", oldDSN)))

	if err := c.Configure(); err != nil {
		t.Fatal(err)
	}

	waitConnections(t, checkPool, "smsc-old", 1)

	c.Shutdown()
	waitConnections(t, checkPool, "smsc-old", 0)
}
