# Learning Notes

My notes and "why did I do it this way" answers from building mini-redis.

## Part 1: Simple TCP Server

### Level 1: Bind and Listen
*   **Why raw TCP instead of HTTP?** Both can keep a persistent connection open, so that's not the deciding factor. The real trade-off is that HTTP adds header overhead which takes extra CPU to parse, and it's stuck in a request-response model, plain HTTP doesn't give you free-form bidirectional communication like a raw TCP connection does. On top of that, we want to build our own custom protocol (RESP) on top of TCP, so wrapping everything in HTTP would just get in the way.
*   **Bind vs Listen:**
    *   *Bind:* Claims a specific port for your program so no other program can use it.
    *   *Listen:* Tells the OS to start accepting and queuing incoming connections on that port.
*   **How does one port handle 1,000 clients?** The OS doesn't just use the port number alone. It identifies each connection by a 4-tuple: `(Source IP, Source Port, Dest IP, Dest Port)`. So even though all clients connect to the same port (e.g. 6379), each connection is unique. Under the hood there's a *listening socket* that waits for new connections and a separate *connection socket* created for each client.
*   **Why `defer conn.Close()`?**
    *   *Proximity:* You write it right after opening the resource so you don't forget to close it later.
    *   *Guaranteed cleanup:* `defer` runs right before the function returns, no matter how many return paths there are or even if a panic happens (won't run on `os.Exit()` though).
    *   *Prevents leaks:* Makes sure OS file descriptors and memory get freed.

### Level 2: Read Raw Bytes
The `io.Reader` interface (which `net.Conn` implements) is a contract every implementation follows. What matters:
*   **You pick the buffer size.** If the data is bigger, `Read` fills the buffer and the rest waits in the OS buffer for the next `Read`.
*   **Process `n` bytes before checking `err`.** Both can come back together (e.g. the last chunk arrives with `io.EOF`).
*   **`Read()` blocks** until data arrives, the connection closes, or a timeout hits.
*   **TCP is a byte stream, not messages.** `"hello"` + `"world"` can arrive as `"helloworld"`, or `"hello"` as `"he"` + `"llo"`. So you need app-level framing (RESP, newlines, length prefixes).

*Note: I'm grouping all network errors together for now to keep the code simple.*

*TODO: the `PING` check in Level 7 only works because the message is tiny and arrives in one `Read`. Proper framing (e.g. `bufio.Reader` with `ReadString('\n')`, or RESP in Part 2) is needed before relying on this.*

### Level 3: Handle Disconnects Cleanly
*   **EOF is not an error.** When the client closes the connection, `Read` returns `io.EOF`. This isn't a crash or a bug, it's the normal signal that says "the other side is done talking." We handle it by breaking out of the read loop and letting the `defer` block clean up the socket. Ignoring it leads to resource leaks down the line.

### Level 4: Accept Loop
The accept loop is `for { conn, err := ln.Accept() ... }`. The question is: when `Accept()` returns an error, should the server stop or keep going?
*   **`net.ErrClosed` → stop.** It means the listener was closed on purpose. We exit the loop and `return nil`, because a planned shutdown isn't a failure and shouldn't reach `log.Fatal`. *(Nothing closes the listener yet, so this branch is unused until graceful shutdown is added in Part 10.)*
*   **Any other error → keep going.** These are usually temporary problems, like running out of file descriptors. We log the error and `continue`, so one failed `Accept()` doesn't kill the server or the clients it already has.
*   **CPU protection → sleep before retrying.** If the error doesn't go away, `Accept()` returns the same error instantly on every call. Without a pause the loop becomes: fail → log → retry → fail → log → retry, thousands of times per second. That pins a CPU core at 100% and floods the logs. A short `time.Sleep(100 * time.Millisecond)` caps it at about 10 retries per second, which gives the system time to recover.
*   **One client at a time (for now).** The next `Accept()` only runs after the current client disconnects. A second `nc` still connects, because the OS finishes the TCP handshake and queues it, but it gets no reply until the first client leaves. Level 5 (goroutine per connection) fixes this.
