# SMSC

Free Short Message Service Center.

SMSC is an experimental Short Message Service Center whose behavior is defined by a
[Particle](https://github.com/octetworks/particle) configuration. The Go host
provides modules for logging, PostgreSQL, JSON, and HTTP; the configuration
connects them and registers callbacks.

The project is in an active experimental stage. Module APIs and the example
configuration may change without backward compatibility.

## Modules

| Module     | API                                                                                    |
|------------|----------------------------------------------------------------------------------------|
| `log`      | `SetLevel`, `Trace`, `Debug`, `Info`, `Warn`, `Error`                                  |
| `json`     | `Decode`, `Encode`                                                                     |
| `postgres` | `Connect` → object with `Ping`, `Exec`, `Query`                                        |
| `http`     | `Server({"address": ...})` → object with `Get`, `Post`, `Put`, `Patch`, `Delete`, `On` |

Status constants are exposed as `http.StatusOK`, `http.StatusCreated`,
`http.StatusBadRequest`, `http.StatusNotFound`,
`http.StatusInternalServerError`, and others.

## Configuration

The default configuration is [`config/main.ptc`](config/main.ptc):

```ptc
log      = module("log");
postgres = module("postgres");
http     = module("http");
json     = module("json");

db, err = postgres.Connect("postgres://smsc:smsc@localhost:5432/smsc?sslmode=disable");
if err {
    log.Error(err);
    return err;
}

server, err = http.Server({"address": "127.0.0.1:8080"});
if err {
    log.Error(err);
    return err;
}

server.Get("/health", func(request, response) {
    response.Json({"status": true});
});

server.Post("/echo", func(request, response) {
    message, err = json.Decode(request.Body);
    if err {
        response.Status = http.StatusBadRequest;
        response.Json({"error": "invalid JSON body"});
        return;
    }

    response.Status = http.StatusCreated;
    response.Json(message);
});
```

## Run

Start PostgreSQL:

```sh
docker compose up -d
```

Run SMSC:

```sh
go run . -c config/main.ptc
```

Try the API:

```sh
curl http://127.0.0.1:8080/health

curl -X POST http://127.0.0.1:8080/echo \
  -H 'Content-Type: application/json' \
  -d '{"text":"hello"}'

curl http://127.0.0.1:8080/db/42
```

## Tests

```sh
go test ./...
go vet ./...
go test -race ./...
```
