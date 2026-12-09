# gotel

`gotel` is a Go library for handy observability. It is a wrapper around the OpenTelemetry Go library that provides a simplified API for instrumenting your Go applications.

`gotel` offers the following features:

- A simplified API for instrumenting your Go applications: log messages, metrics, and traces.
- OpenTelemetry exporters via OTLP gRPC
- A configuration struct that can be loaded from environment variables.
- A no-op telemetry provider that can be used as a fallback when the exporter fails.

## Installation

To install `gotel`, use `go get`:

```sh
go get github.com/lucavallin/gotel
```

## Usage

To use `gotel`, you need to create an instance `gotel.Telemetry` and use it to instrument your application. `gotel.NoopTelemetry` has the same methods and does nothing, so it can stand in for `gotel.Telemetry` when telemetry is disabled or fails to start.

`gotel` does not export an interface for this. Declare one in your program with the methods you use, as in the example below: both `*gotel.Telemetry` and `*gotel.NoopTelemetry` satisfy it.

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/lucavallin/gotel"
)

// telemetry lists the gotel methods this program uses.
type telemetry interface {
	LogInfo(args ...any)
	Shutdown(ctx context.Context)
}

func main() {
	ctx := context.Background()

	telemConfig, err := gotel.NewConfigFromEnv()
	if err != nil {
		fmt.Println("failed to load telemetry config")
		os.Exit(1)
	}

	// Initialize telemetry. If the exporter fails, fallback to nop.
	var telem telemetry
	telem, err = gotel.NewTelemetry(ctx, telemConfig)
	if err != nil {
		fmt.Println("failed to create telemetry, falling back to no-op telemetry")
		telem, _ = gotel.NewNoopTelemetry(telemConfig)
	}
	defer telem.Shutdown(ctx)

	telem.LogInfo("telemetry initialized")
}
```

`LogInfo`, `LogError`, and `LogFatal` log at the info, error, and fatal level, formatting their arguments like `fmt.Sprint`; `LogFatal` then calls `os.Exit(1)`. `LogErrorln` and `LogFatalln` are deprecated in favor of `LogError` and `LogFatal`. The deprecated methods format like `fmt.Sprintln`, which always puts spaces between arguments, so add spaces to string arguments when you switch: `LogErrorln("failed:", err)` becomes `LogError("failed: ", err)`.

`gotel` also provides middleware for `gin`, which can be used to instrument your web applications. If you use your own interface as above, add the middleware methods to it (`LogRequest() gin.HandlerFunc`, `MeterRequestDuration() gin.HandlerFunc`, `MeterRequestsInFlight() gin.HandlerFunc`). Here is an example:

```go
...
r := gin.New()
r.Use(telem.LogRequest())
r.Use(telem.MeterRequestDuration())
r.Use(telem.MeterRequestsInFlight())
...
```

## Development

The repository contains a `justfile` with useful commands for development. To see the list of available commands, run `just`:

```sh
❯ just
Available recipes:
    build        # Build the gotel package
    default      # Default recipe
    deps         # Install dependencies
    gen-mocks    # Generate mocks
    help         # Show help message
    lint *ARGS   # Run linter (--fix to fix issues)
    test json="" # Run tests (--json to output coverage in json format)
```

## Contributing

Contributions are welcome! For bug reports, feature requests, or questions, please [open an issue](https://github.com/lucavallin/gotel/issues/new). For pull requests, fork the repository and submit a PR.
