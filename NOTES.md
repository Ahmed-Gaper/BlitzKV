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
The `io.Reader` interface (which `net.Conn` implements) is one of the most important abstractions in Go. Its docs are basically a contract that every implementation must follow. Here's what matters:
*   **Buffer size is your call.** You pick the size (e.g. `make([]byte, 1024)`). If the incoming data is bigger, `Read` fills the buffer to capacity and returns. The rest stays in the OS buffer waiting for the next `Read` call.
*   **Always process `n` bytes before checking `err`.** Both can come back at the same time — for example, a connection might drop mid-read, giving you some data *and* an error. The last chunk of data might arrive together with `io.EOF`, or the EOF might show up on the next `Read`.
*   **`Read()` blocks** until data shows up, the connection closes, or a timeout hits. It won't return early with nothing.
*   **TCP is a byte stream, not a message protocol.** TCP guarantees byte order and delivery, but it has no idea where one message ends and the next starts. It can merge `"hello"` and `"world"` into one `"helloworld"` read, or split `"hello"` into `"he"` and `"llo"` across two reads. That's why you need app-level framing (like RESP, or newlines, or length prefixes) to figure out message boundaries yourself.

*Note: I'm grouping all network errors together for now to keep the code simple.*

### Level 3: Handle Disconnects Cleanly
*   **EOF is not an error.** When the client closes the connection, `Read` returns `io.EOF`. This isn't a crash or a bug — it's the normal signal that says "the other side is done talking." We handle it by breaking out of the read loop and letting the `defer` block clean up the socket. Ignoring it leads to resource leaks down the line.