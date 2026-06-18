# SysGuard

Real-time system monitoring dashboard. Go API server collects metrics from a lightweight agent and serves a live-updating JS dashboard with Canvas gauges, CPU history charts, process tables, and automatic alerts.

## Architecture

```
┌─────────────────┐     POST /api/metrics     ┌──────────────────┐
│  sysguard-agent │ ────────────────────────> │  sysguard-api    │
│  (Go / Rust)    │         JSON body         │  (Go server)     │
│                 │                           │                  │
│  - WMI queries  │                           │  - SQLite store  │
│  - CPU/Mem/Disk │                           │  - Alert engine  │
│  - Network/Procs│                           │  - SSE push      │
└─────────────────┘                           └────────┬─────────┘
                                                        │
                                              GET /api/metrics/stream
                                                        │
                                                        v
                                              ┌──────────────────┐
                                              │  Dashboard       │
                                              │  (Vanilla JS)    │
                                              │                  │
                                              │  - Canvas gauges │
                                              │  - CPU chart     │
                                              │  - Process table │
                                              │  - Alert log     │
                                              └──────────────────┘
```

## Quick start

```powershell
# Terminal 1 - API server
cd api
$env:SYSGUARD_PORT=8080
go build -o sysguard-api.exe .
.\sysguard-api.exe

# Terminal 2 - Agent
cd agent
go build -o sysguard-agent.exe .
.\sysguard-agent.exe --api-url=http://localhost:8080 --interval=5

# Open http://localhost:8080 in a browser
```

No external dependencies for the Go agent. On Windows it uses WMI via PowerShell to collect system metrics. The Rust agent alternative requires the MSVC toolchain.

## Components

### api/ (Go)
HTTP server that serves three things:
- **REST endpoints** — ingest metrics, query latest/history, list alerts
- **SSE endpoint** — pushes live metrics to connected dashboards
- **Static dashboard** — serves the JS frontend from `../ui/`

Built with Go stdlib only (`net/http`, `encoding/json`, `sync`). Persists metrics to `sysguard.json` on disk every 30 seconds.

### agent/ (Go)
Collects real system metrics every N seconds and POSTs them to the API. No external Go modules — uses `os/exec` to run PowerShell WMI queries:

| Metric | PowerShell Source |
|--------|------------------|
| CPU % | `Win32_Processor.LoadPercentage` |
| Memory | `Win32_OperatingSystem` |
| Disk | `Win32_LogicalDisk` (DriveType=3) |
| Network | `Win32_NetworkAdapterStatistics` |
| Processes | `Get-Process` (top 20 by CPU) |

### agent/src/ (Rust, alternative)
Same functionality written in Rust using the `sysinfo` crate, `ureq` for HTTP, and `serde` for JSON. Compiles with `cargo build --release --target x86_64-pc-windows-msvc`. Requires Visual Studio Build Tools with the VC++ workload.

### ui/ (Vanilla JS)
Zero-dependency dashboard. Canvas 2D API for:
- Arc gauges with color thresholds (green/yellow/red at 60%/80%)
- CPU usage line chart (last 60 data points)
- Top 20 processes table (sorted by CPU, live updates)
- Alert panel with severity coloring

Connects to the API via `EventSource` for SSE and `fetch()` for REST.

## API reference

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/metrics` | Ingest a metrics snapshot |
| `GET` | `/api/metrics/latest` | Latest snapshot (all or by `?hostname=`) |
| `GET` | `/api/metrics/history?hostname=X&limit=N` | Time series data |
| `GET` | `/api/metrics/stream` | SSE endpoint for live updates |
| `GET` | `/api/alerts?limit=N` | Recent alerts |
| `GET` | `/` | Dashboard UI |

## Configuration

**Agent flags:**
- `--api-url` — API server address (default `http://localhost:8080`)
- `--interval` — Collection interval in seconds (default `5`)

**Environment variables:**
- `SYSGUARD_PORT` — API server port (default `8080`)

## License

MIT
