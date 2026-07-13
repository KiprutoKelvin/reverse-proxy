# Custom HTTP/1.1 Reverse Proxy in Go

A low-level implementation of an HTTP/1.1-compliant **reverse proxy** built entirely on top of raw TCP sockets using Go's standard `net` package. This project skips high-level abstractions (like `net/http/httputil`) and instead manually parses, structures, and re-serializes live HTTP wire traffic from scratch.

---

## Architectural Workflow

The reverse proxy sits between the client and the upstream backend, accepting raw TCP connections, parsing them into structured requests, and forwarding them on.

```text
               ┌──────────────────────────────────────┐
               │         Custom Reverse Proxy          │
               │             (Port :8080)              │
               └──────────────────┬───────────────────┘
                                  │
         1. Accepts TCP Connection│ 3. Serializes & Forwards
            & Parses HTTP Stream  │    Request Upstream
                                  ▼
┌────────────┐          ┌──────────────────┐          ┌──────────────────┐
│   Client   ├─────────►│ handleConnection ├─────────►│ Upstream Backend │
│            │◄─────────┤                  │◄─────────┤   (Port :3001)   │
└────────────┘          └──────────────────┘          └──────────────────┘
         ▲                                                     │
         └────────────────── 4. io.Copy() ────────────────────┘
                             Direct Response Piping
```

## Technical Features

- **Raw Socket Level Processing** — Accepts live incoming TCP connections with `net.Listen`, handling each one in its own goroutine via `go handleConnection(conn)`.
- **HTTP Request Line Parsing** — Splits the request line into method, path, and HTTP version using `strings.SplitN`.
- **Header Tokenization & MIME Canonicalization** — Reads headers line-by-line with `bufio.Reader`, splitting on the first colon and normalizing header keys with `textproto.CanonicalMIMEHeaderKey` (e.g. `content-length` → `Content-Length`).
- **Payload Bound Enforcement** — Once `Content-Length` is known, reads the exact number of body bytes using `io.ReadFull`, avoiding truncated or fragmented payloads.
- **Request Re-serialization** — Rebuilds a standards-compliant HTTP/1.1 byte stream from the parsed `Request` struct (`serialize`) before forwarding it upstream.
- **Zero-Copy Response Piping** — Uses `io.Copy(conn, upstream)` to stream the backend's response straight back to the client without buffering it in memory.
- **Failover Handling** — If the upstream `net.Dial` fails, the proxy writes a clean, wire-compliant `502 Bad Gateway` response back to the client instead of hanging or crashing.

## Technical Design Decisions

### 1. Payload-First Ordering
The proxy fully reads and buffers the incoming request — request line, headers, and body — **before** dialing the upstream backend. This guarantees the backend receives an accurate `Content-Length` and a complete, untruncated body, rather than racing a partial read against a live connection.

### 2. Zero-Allocation Response Duplexing
Rather than reading the backend's response into a buffer and re-parsing it, the proxy uses `io.Copy(conn, upstream)` to pipe bytes directly from the backend socket to the client socket as they arrive. This keeps memory usage flat regardless of response size.

## Project Structure

```text
.
├── backend/
│   ├── go.mod        # Upstream test server module
│   └── main.go        # Upstream Target Server (Test Environment)
├── go.mod              # Reverse proxy module
├── main.go             # Proxy Gateway Core (Listener, Parsing, Serialization)
└── README.md
```

## Setup and Local Testing

### Step 1: Start the Upstream Backend

```bash
cd backend
go run main.go
```

```text
backend server listening on :3001
```

### Step 2: Start the Reverse Proxy

In a separate terminal, from the project root:

```bash
go run main.go
```

The proxy begins listening on port `:8080` and forwards incoming connections to the backend on `:3001`.

### Step 3: Send a Test Request

```bash
curl -i -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello Go!", "status": "testing"}'
```

### Expected Output

```http
HTTP/1.1 200 OK
Content-Type: text/plain; charset=utf-8
Date: Mon, 13 Jul 2026 13:41:00 GMT
Content-Length: 61

Hello World from the backend you made a POST request and the path was /
```

> Note: `Content-Length` on the request is optional in this example — if omitted, `curl` will set it automatically. The proxy only reads a body if `Content-Length` is present and greater than zero.

## Known Limitations

This is an educational/reference implementation, not a production-ready proxy. A few things to be aware of:

- No support for `Transfer-Encoding: chunked` request bodies — only `Content-Length`-delimited bodies are parsed.
- No connection keep-alive / persistent connection reuse; each request opens a fresh upstream dial.
- No timeouts on reads/writes, so a slow or malicious client can hold a goroutine open indefinitely.
- Backend address (`localhost:3001`) is hardcoded rather than configurable.
- No TLS support.

These are natural next steps if you want to extend the project further.