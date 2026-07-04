# dlt-filter

Live split-view TUI for DLT (Diagnostic Log & Trace) protocol. Connects to a DLT daemon over TCP, parses binary DLT messages using `godlt`, matches them against JSON-defined event templates, and displays all logs (left) / matched events (right) in real time.

## Architecture

```
DLT Daemon (TCP :3490)
    │
    ▼ dlt.go (TCP framing + godlt parsing)
    │   Reads raw DLT messages from socket,
    │   frames by 16-bit length from standard header,
    │   parses with message.CreateFromBytes(data, false, ""),
    │   sends parsed text lines via buffered channel
    │   └── per-message panic guard (recover) against godlt bugs
    │
    ├──► tui.go (Bubble Tea)
    │       ├── Left viewport — all messages (live, scrollable)
    │       ├── Right viewport — matched messages only (live, scrollable)
    │       ├── Header — host, port, template count, match count
    │       └── Footer — line count, match count, quit hint
    │
    ├──► session_<ts>.dlt — All DLT messages as text
    └──► events_<ts>.dlt — Matched messages only
               │
               └── filter.go (template matching)
                    LoadTemplates(path) → []*Template
                    MatchLine(line) → *Template
```

## Files

- `main.go` — Entry point, flag parsing (`--host`, `--port`, `--template`, `--session-dir`, `--no-session`), wires everything, starts TUI
- `dlt.go` — TCP connection, binary message framing by length in standard header (offset 2), per-message `recover()` guard, parses with godlt `CreateFromBytes()`, sends `LineMessage` via channel
- `filter.go` — `Template{Name, Match, compiledRegex}`, `LoadTemplates(path)`, `MatchLine(line) *Template`
- `filter_test.go` — Table-driven tests: `TestLoadTemplates`, `TestMatchLine`
- `tui.go` — Bubble Tea model with two viewports, file writers (session + events), auto-scroll, header/footer
- `debug_test.go` — Integration test connecting to a real DLT daemon, frames and parses 5 messages
- `events.json` — 10 template categories with regex match patterns

## DLT Message Format (godlt msg.String())

Each parsed DLT message produces a space-separated line:

```
<storage_ts> <timestamp> <counter> <ecu_id> <app_id> <ctx_id> <session> <type> <level> <verbose> <noar> <payload_args...>
```

The `godlt` String() output omits standard header timestamp and session if not present.

## Template Format (`events.json`)

```json
[
  { "name": "thermal",    "match": "shutdown|thermal|temperature" },
  { "name": "connection", "match": "connection lost|disconnected|reconnecting" },
  { "name": "auth",       "match": "Authentication failed" },
  { "name": "hardware",   "match": "hardware fault|I/O error|CRC mismatch" },
  { "name": "overflow",   "match": "buffer overflow|stack overflow" },
  { "name": "timeout",    "match": "timed out|watchdog timeout" },
  { "name": "fatal",      "match": "Fatal:" },
  { "name": "sensor",     "match": "reading out of range|communication failure" },
  { "name": "clock",      "match": "clock drift" },
  { "name": "disk",       "match": "disk I/O error" }
]
```

## Flags

```
--host 127.0.0.1          DLT daemon host (default: 127.0.0.1)
--port 3490               DLT daemon port (default: 3490)
--template events.json    Event templates file
--session-dir .           Output directory for log files (default: cwd)
--no-session              Skip writing session file (matched events still written)
```

## Output Files

- `session_<YYYYMMDD_HHMMSS>.dlt` — All DLT messages as text (unless `--no-session`)
- `events_<YYYYMMDD_HHMMSS>.dlt` — Matched messages in this format:
  ```
  [template_name]
  Full matched line

  [another_template]
  Another matched line
  ```
  (Each entry = `[name]` line, matched line, then two blank lines)

## Usage

```bash
go build -o dlt-filter .
./dlt-filter --host 192.168.1.100 --port 3490 --template events.json
```

## Fake Daemon

A companion fake DLT daemon for testing lives at:
`/home/chandan/projects/dlt_logs_parser/dlt_fake_daemon/`

```bash
go build -o dlt-fake-daemon .
./dlt-fake-daemon           # listens on :3490, generates ~1000 msg/s
```

The fake daemon generates AUTOSAR-compliant DLT v1 messages (LittleEndian payload, standard header with ECU ID, verbose string args with null terminator). Log levels follow the AUTOSAR spec: FATAL=1, ERROR=2, WARN=3, INFO=4, DEBUG=5, VERBOSE=6.

## Known godlt Bugs & Workarounds

- **`godlt` always reads argument type-info as LittleEndian** regardless of MSBF flag. The fake daemon and dlt-filter both use MSBF=0 (LittleEndian) to match.
- **String length handling**: godlt subtracts 1 from the string length field (expects a null terminator). The fake daemon adds `\x00` and increments length by 1.
- **Per-message panic guard**: dlt.go wraps `CreateFromBytes` with `recover()` to prevent any godlt parsing panic from crashing the entire TUI session.

## Cross-platform

Pure Go — compiles and runs on Windows, Linux, and macOS. No external C dependencies or DLT tools required.

## Dependencies (Go modules)

- `github.com/mukangt/godlt` — DLT protocol message parsing
- `github.com/charmbracelet/bubbletea` — TUI framework
- `github.com/charmbracelet/bubbles` — Viewport component
- `github.com/charmbracelet/lipgloss` — Styling
