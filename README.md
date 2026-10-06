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

Right now the server accepts clients one after another, reads raw bytes, writes a reply back, and shuts each connection down cleanly on disconnect.

```bash
nc localhost 6379
```

Type `PING` and hit Enter - you get `PONG` back (case-insensitive). Anything else returns `-ERR unknown command`. The server logs every byte it receives and sends. `Ctrl+C` to disconnect; the server handles the EOF without crashing and keeps accepting the next client.

_Note: clients are handled one at a time for now, so a second `nc` session will wait until the first one disconnects (that's Level 5)._

## Roadmap: Part 1 (Simple TCP Server)

- [x] **Level 1** — Bind and listen on a TCP port.
- [x] **Level 2** — Read raw bytes from the client.
- [x] **Level 3** — Handle client disconnect (EOF) cleanly.
- [x] **Level 4** — Accept loop (keep accepting after a client leaves).
- [ ] **Level 5** — Handle multiple clients at once (goroutines).
- [x] **Level 6** — Write a reply back to the client.
- [x] **Level 7** — Basic command handling (PING → PONG).

_Future parts: RESP parsing, in-memory storage, concurrency safety, core Redis commands, persistence, and more._
