package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	token    string
	clientMu sync.Mutex
	clientConn net.Conn
	clientReader *bufio.Reader
	dataChan = make(chan net.Conn, 10)
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	token = os.Getenv("REPAIRBOT_TOKEN")
	if token == "" {
		log.Fatal("REPAIRBOT_TOKEN is required")
	}

	go listenControl()
	go listenData()
	listenSSH()
}

func listenControl() {
	ln, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalf("control listen: %v", err)
	}
	log.Println("[control] listening on :9000")
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[control] accept error: %v", err)
			continue
		}
		go handleControl(conn)
	}
}

func handleControl(conn net.Conn) {
	if tc, ok := conn.(*net.TCPConn); ok {
		tc.SetKeepAlive(true)
		tc.SetKeepAlivePeriod(5 * time.Second)
	}

	addr := conn.RemoteAddr().String()
	log.Printf("[control] client connected from %s", addr)

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("[control] read error from %s: %v", addr, err)
		conn.Close()
		return
	}

	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "HELLO ") || strings.TrimPrefix(line, "HELLO ") != token {
		log.Printf("[control] invalid auth from %s", addr)
		fmt.Fprintf(conn, "ERR\n")
		conn.Close()
		return
	}

	fmt.Fprintf(conn, "OK\n")
	log.Printf("[control] client authenticated from %s", addr)

	clientMu.Lock()
	if clientConn != nil {
		log.Println("[control] replacing existing client connection")
		clientConn.Close()
	}
	clientConn = conn
	clientReader = reader
	clientMu.Unlock()

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("[control] client disconnected: %v", err)
			clientMu.Lock()
			if clientConn == conn {
				clientConn = nil
				clientReader = nil
			}
			clientMu.Unlock()
			conn.Close()
			return
		}
		line = strings.TrimSpace(line)
		if line == "PING" {
			clientMu.Lock()
			if clientConn == conn {
				fmt.Fprintf(conn, "PONG\n")
			}
			clientMu.Unlock()
		}
	}
}

func listenData() {
	ln, err := net.Listen("tcp", ":9001")
	if err != nil {
		log.Fatalf("data listen: %v", err)
	}
	log.Println("[data] listening on :9001")
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[data] accept error: %v", err)
			continue
		}
		log.Printf("[data] tunnel connection from %s", conn.RemoteAddr())
		dataChan <- conn
	}
}

func listenSSH() {
	ln, err := net.Listen("tcp", ":2222")
	if err != nil {
		log.Fatalf("ssh listen: %v", err)
	}
	log.Println("[ssh] listening on :2222")
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[ssh] accept error: %v", err)
			continue
		}
		go handleSSH(conn)
	}
}

func handleSSH(sshConn net.Conn) {
	addr := sshConn.RemoteAddr().String()
	log.Printf("[ssh] connection from %s", addr)

	clientMu.Lock()
	cc := clientConn
	if cc == nil {
		clientMu.Unlock()
		log.Printf("[ssh] no client connected, rejecting %s", addr)
		sshConn.Close()
		return
	}
	log.Printf("[ssh] sending TUNNEL signal to client")
	fmt.Fprintf(cc, "TUNNEL\n")
	clientMu.Unlock()

	var dataConn net.Conn
	select {
	case dataConn = <-dataChan:
		log.Printf("[ssh] got data connection, bridging for %s", addr)
	case <-time.After(5 * time.Second):
		log.Printf("[ssh] timeout waiting for data connection, rejecting %s", addr)
		sshConn.Close()
		return
	}

	bridge(sshConn, dataConn)
	log.Printf("[ssh] tunnel closed for %s", addr)
}

func bridge(a, b net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		io.Copy(a, b)
		a.Close()
	}()
	go func() {
		defer wg.Done()
		io.Copy(b, a)
		b.Close()
	}()
	wg.Wait()
}
