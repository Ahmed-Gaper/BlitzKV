package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

const (
	addr       = ":6379"
	bufferSize = 1024
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	log.Printf("listening on %s", ln.Addr())

	for {
		conn, err := ln.Accept()

		if errors.Is(err, net.ErrClosed) {
			return nil
		}

		if err != nil {
			log.Printf("error: %v", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}
		handleConnection(conn)

	}

}

func handleConnection(conn net.Conn) {
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("close connection: %v", err)
		}
	}()

	log.Printf("client connected: %s", conn.RemoteAddr())

	buf := make([]byte, bufferSize)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			log.Printf("received %d bytes: %q", n, buf[:n])

			var reply []byte
			cleanBuf := bytes.TrimRight(buf[:n], "\r\n")

			if bytes.EqualFold(cleanBuf, []byte("ping")) {
				reply = []byte("PONG\n")

			} else {
				reply = []byte("-ERR unknown command\n")
			}

			_, err := conn.Write(reply)
			if err != nil {
				log.Printf("write error from %s: %v", conn.RemoteAddr(), err)
				return
			}
			log.Printf("sent %d bytes: %q", len(reply), reply)

		}

		if errors.Is(err, io.EOF) {
			log.Printf("client disconnected: %s", conn.RemoteAddr())
			return
		}
		if err != nil {
			log.Printf("read error from %s: %v", conn.RemoteAddr(), err)
			return
		}
	}
}
