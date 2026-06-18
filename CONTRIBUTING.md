# Contributing

## Building

```powershell
# Go API
cd api
go build -o sysguard-api.exe .

# Go agent
cd agent
go build -o sysguard-agent.exe .
```

## Code style

- No external dependencies in Go code unless necessary. The project intentionally uses only the Go standard library for all runtime functionality.
- No AI-generated code patterns. Write straightforward, readable code that a human would write.
- Comment only when the intent is not obvious from the code. Let the code speak.

## Pull requests

Keep them small and focused on a single change. Before submitting:

1. `go build` passes with no errors
2. The server starts and responds on the configured port
3. The agent sends data and the dashboard renders it

## Adding a new metric

1. Add the field to the JSON struct in both `agent/agent.go` (agent side) and `api/store.go` (API side)
2. Add the WMI query in the agent's `collect()` function
3. Add the gauge or display element in `ui/app.js`
4. Verify the full round trip: agent POSTs it, API stores it, dashboard shows it

## Adding an alert rule

1. Add the evaluation logic in `api/store.go` inside `evaluateAlertsLocked()`
2. Alerts auto-appear in the dashboard via SSE and the `/api/alerts` endpoint

## Rust agent

The Rust agent at `agent/src/` is maintained as an alternative implementation. If you change the metrics schema, update `agent/src/types.rs` to match. Build with MSVC toolchain:

```powershell
cd agent
cargo build --release --target x86_64-pc-windows-msvc
```
