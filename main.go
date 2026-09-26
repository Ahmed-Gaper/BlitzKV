package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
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

	conn, err := ln.Accept()
	if err != nil {
		ln.Close()
		return fmt.Errorf("accept: %w", err)
	}

	if err := ln.Close(); err != nil {
		log.Printf("close listener: %v", err)
	}

	handleConnection(conn)
	return nil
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