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

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	token := os.Getenv("REPAIRBOT_TOKEN")
	if token == "" {
		log.Fatal("REPAIRBOT_TOKEN is required")
	}

	server := os.Getenv("REPAIRBOT_SERVER")
	if server == "" {
		server = "localhost"
	}

	for {
		err := run(server, token)
		log.Printf("[client] disconnected: %v", err)
		log.Println("[client] reconnecting in 10s...")
		time.Sleep(10 * time.Second)
	}
}

func run(server, token string) error {
	controlAddr := server + ":9000"
	log.Printf("[client] connecting to %s", controlAddr)

	conn, err := net.DialTimeout("tcp", controlAddr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("dial control: %w", err)
	}
	defer conn.Close()

	if tc, ok := conn.(*net.TCPConn); ok {
		tc.SetKeepAlive(true)
		tc.SetKeepAlivePeriod(5 * time.Second)
	}

	log.Printf("[client] connected, authenticating")
	fmt.Fprintf(conn, "HELLO %s\n", token)

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read auth response: %w", err)
	}

	if strings.TrimSpace(line) != "OK" {
		return fmt.Errorf("auth failed: %s", strings.TrimSpace(line))
	}
	log.Println("[client] authenticated")

	go pingLoop(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read control: %w", err)
		}
		cmd := strings.TrimSpace(line)
		switch cmd {
		case "TUNNEL":
			log.Println("[client] received TUNNEL signal")
			go openTunnel(server)
		case "PONG":
			// expected
		default:
			log.Printf("[client] unknown command: %s", cmd)
		}
	}
}

func pingLoop(conn net.Conn) {
	for {
		time.Sleep(5 * time.Second)
		_, err := fmt.Fprintf(conn, "PING\n")
		if err != nil {
			return
		}
	}
}

func openTunnel(server string) {
	dataAddr := server + ":9001"
	log.Printf("[tunnel] connecting to server data port %s", dataAddr)

	dataConn, err := net.DialTimeout("tcp", dataAddr, 5*time.Second)
	if err != nil {
		log.Printf("[tunnel] failed to connect to data port: %v", err)
		return
	}

	log.Println("[tunnel] connecting to localhost:22")
	localConn, err := net.DialTimeout("tcp", "localhost:22", 5*time.Second)
	if err != nil {
		log.Printf("[tunnel] failed to connect to localhost:22: %v", err)
		dataConn.Close()
		return
	}

	log.Println("[tunnel] bridging data <-> localhost:22")
	bridge(dataConn, localConn)
	log.Println("[tunnel] closed")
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
