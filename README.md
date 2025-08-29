# HTTPfromTCP

A tiny, educational HTTP/1.1 server built **directly on TCP** in Go — to learn how things really work under the hood.

> ⚠️ This is a learning project. Not production-ready. For curiosity, not benchmarks.

---

## Why

I wanted to understand Go’s advanced concepts *by building them into something real*: an HTTP server that speaks over raw TCP sockets. No `net/http` magic — just sockets, bytes, and a state machine.

Time spent (because it matters): **6h 26m coding**, **44m tests**, and a totally scientific amount of **🤦 head-banging** during debugging.

---

## What I learned / used

* **Learning TCP and UDP**: Learned how tcp works and implemented communication between tcp and UDP
* **io.Reader / io.Writer**: streaming bytes in and out, partial reads, EOF handling
* **Interfaces done right**: clean seams around parsing and connection handling
* **Enums with `String()`**: readable states & errors
* **State machine**: parse line → headers → body → done / error
* **HTTP/1.1 basics**: request line, headers, `Content-Length`, `Connection: close`
* **Packet fragmentation**: handling data that arrives in chunks (no assumptions!)
* **Byte-by-byte parsing**: single-slice buffer management; consume/compact safely
* **Testing discipline**: unit tests for header parsing & request assembly
* **Use of atomic**: to manage server closing state used atomic

---

## Quick start

```bash
# clone
git clone https://github.com/souravlayek/HTTPfromTCP.git
cd HTTPfromTCP

# run (if there's a main)
go run ./cmd/httpserver

```

Then in another terminal:

```bash
curl -v http://localhost:42069
```

You should see a clean `HTTP/1.1 200 OK` with the response body.

> If you don’t have a `main` yet, see the minimal example below.

---

## Minimal example (drop-in `main.go`)

```go
package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/souravlayek/httpfromtcp/internal/request"
	"github.com/souravlayek/httpfromtcp/internal/response"
	"github.com/souravlayek/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w io.Writer, r *request.Request) *server.HandlerError {
		switch r.RequestLine.RequestTarget {
		default:
			response.WriteStatusLine(w, response.HTTP200)
			response.WriteHeaders(w, response.GetDefaultHeaders(len("All good, frfr\n")))
			w.Write([]byte("All good, frfr\n"))
			return nil
		}
	})
	defer server.Close()
    if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
```

---

## How it works (high level)

1. **TCP accept loop**: `net.Listen` + `Accept` a connection per client
2. **Drain request**: read request line and headers (streaming, partial reads OK)
3. **Parse with a state machine**: advance only when there are enough bytes
4. **Respond**: write a well-formed HTTP/1.1 response (correct `Content-Length`)
5. **Close**: for simplicity, `Connection: close` after the response

---


## Testing

```bash
go test ./...
```

What’s covered:

* Header parsing (CRLF rules, duplicates, case-insensitivity policy)
* Request line parsing (method, path, version)

---

## Limitations (by design)

* Only HTTP/1.1 basics (no chunked encoding, no keep-alive pooling yet)
* Simple responses (text/plain); no routing/static files/etc.
* No TLS (it’s TCP on purpose)
* Minimal error reporting to clients

---

## License

MIT (or whatever you choose).

---

## Note on AI usage

This README was drafted with ChatGPT — **only the README**.
All code and learning are mine. The goal was clarity, not shortcuts.

---

If you’re reading this because you also want to learn: clone it, break it, log everything, and fix it. That’s where the real understanding comes from.
