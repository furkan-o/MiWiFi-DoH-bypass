package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"
	"runtime/debug"
)

const listenAddr string = "127.0.0.1:5353"
const bufferSize int = 4096
const DoHAddr string = "https://1.1.1.1/dns-query"

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	},
}

func main() {
	debug.SetGCPercent(20)
	connection, err := net.ListenPacket("udp", listenAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to listen on %s: %v\n", listenAddr, err)
		os.Exit(1)
	}
	defer connection.Close()

	fmt.Printf("DoH Proxy %s watching on \n", listenAddr)

	for {
		buffer := make([]byte, bufferSize)
		bytesRead, addr, err := connection.ReadFrom(buffer)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
			continue
		}

		query := make([]byte, bytesRead)
		copy(query, buffer[:bytesRead])

		go handleQuery(connection, addr, query)
	}
}

func handleQuery(connection net.PacketConn, addr net.Addr, query []byte) {
	if len(query) < 12 {
		return
	}

	response, err := forwardDoH(query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "DoH query failed: %v\n", err)
		return
	}

	_, err = connection.WriteTo(response, addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write response: %v\n", err)
	}
}

func forwardDoH(query []byte) ([]byte, error) {
	request, err := http.NewRequest("POST", DoHAddr, bytes.NewReader(query))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	request.Header.Set("Content-Type", "application/dns-message")
	request.Header.Set("Accept", "application/dns-message")
	request.ContentLength = int64(len(query)) 

	resp, err := httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}