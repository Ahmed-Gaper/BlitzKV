# mini-redis

A Redis server built from scratch in Go, for learning.

## Why

I'm using this to practice networking and OS concepts while picking up Go. My notes on what I learned at each step are in [NOTES.md](./NOTES.md).

## Run

```bash
go run main.go
```

Starts the server on port `6379`.

## Test

Right now the server accepts one TCP connection, reads raw bytes, and shuts down cleanly on disconnect.

```bash
nc localhost 6379
```

Type something and hit Enter — the server logs the bytes. `Ctrl+C` to disconnect; the server handles the EOF without crashing.

## Roadmap: Part 1 (Simple TCP Server)

- [x] **Level 1** — Bind and listen on a TCP port.
- [x] **Level 2** — Read raw bytes from the client.
- [x] **Level 3** — Handle client disconnect (EOF) cleanly.
- [ ] **Level 4** — Accept loop (keep accepting after a client leaves).
- [ ] **Level 5** — Handle multiple clients at once (goroutines).
- [ ] **Level 6** — Echo messages back to the client.
- [ ] **Level 7** — Basic command handling (PING → PONG).

*Future parts: RESP parsing, in-memory storage, concurrency safety, core Redis commands, persistence, and more.*