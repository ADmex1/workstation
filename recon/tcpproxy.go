package recon

//Unused Tool

// import (
// 	"bufio"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net"
// 	"strings"
// 	"sync"
// 	"time"
// )

// var (
// 	mu         sync.RWMutex
// 	targetHost string
// )

// // SetTargetHost sets the global target host (concurrency-safe).
// // Expect value like "example.com:80" or "192.168.1.1:8080".
// func SetTargetHost(h string) {
// 	mu.Lock()
// 	targetHost = h
// 	mu.Unlock()
// }

// // GetTargetHost returns the current target host (concurrency-safe).
// func GetTargetHost() string {
// 	mu.RLock()
// 	h := targetHost
// 	mu.RUnlock()
// 	return h
// }

// // TcpProxy asks the user for a target host (domain or IP, with optional port)
// // and returns a properly formatted "host:port" string.
// func TcpProxy(reader *bufio.Reader) string {
// 	fmt.Print("Input Website Port (ex: example.com or example.com:80): ")
// 	rawHost, _ := reader.ReadString('\n')
// 	host := strings.TrimSpace(rawHost)

// 	if host == "" {
// 		fmt.Println("{-} No host provided")
// 		return ""
// 	}

// 	if !strings.Contains(host, ":") {
// 		host += ":80"
// 	}
// 	return host
// }

// // TcpProxyProcess sets up a TCP connection to the target Host,
// // forwarding traffic between the local source connection (src)
// // and the remote destination.
// func TcpProxyProcess(src net.Conn, host string) {
// 	start := time.Now()
// 	clientAddr := src.RemoteAddr().String()

// 	tar, err := net.Dial("tcp", host)
// 	if err != nil {
// 		log.Printf("{!} Unreachable Host %s: %v", host, err)
// 		_ = src.Close()
// 		return
// 	}
// 	defer tar.Close()

// 	log.Printf("{+} Connected: client=%s target=%s", clientAddr, host)
// 	defer log.Printf("{-} Disconnected: client=%s target=%s duration=%s", clientAddr, host, time.Since(start).Truncate(time.Millisecond))

// 	// Copy both directions using goroutines
// 	done := make(chan struct{}, 2)

// 	go func() {
// 		if _, err := io.Copy(tar, src); err != nil {
// 			log.Printf("{!} client->target error: %v", err)
// 		}
// 		done <- struct{}{}
// 	}()

// 	go func() {
// 		if _, err := io.Copy(src, tar); err != nil {
// 			log.Printf("{!} target->client error: %v", err)
// 		}
// 		done <- struct{}{}
// 	}()

// 	// Wait for either direction to finish, then return (connections closed by defer)
// 	<-done
// }

// // TcpProxyProcessFromTarget is a convenience wrapper that reads the package-level
// // target host and proxies the given src connection to it.
// func TcpProxyProcessFromTarget(src net.Conn) {
// 	host := GetTargetHost()
// 	if host == "" {
// 		log.Println("{!} No target host configured - closing connection")
// 		_ = src.Close()
// 		return
// 	}
// 	TcpProxyProcess(src, host)
// }

// // StartProxy starts a listener on listenAddr (e.g. ":8080") and forwards any
// // accepted client to the configured target host (GetTargetHost()). It returns
// // the listener and a stop channel. Close the stop channel and call ln.Close()
// // to stop the accept loop.
// func StartProxy(listenAddr string) (net.Listener, chan struct{}, error) {
// 	ln, err := net.Listen("tcp", listenAddr)
// 	if err != nil {
// 		return nil, nil, err
// 	}

// 	stop := make(chan struct{})
// 	log.Printf("{+} Proxy listening on %s -> forwarding to %s", listenAddr, GetTargetHost())

// 	go func() {
// 		for {
// 			conn, err := ln.Accept()
// 			if err != nil {
// 				// If stop is closed and ln was closed, exit goroutine
// 				select {
// 				case <-stop:
// 					return
// 				default:
// 					log.Printf("{!} Accept error: %v", err)
// 					continue
// 				}
// 			}
// 			// Handle each connection concurrently
// 			go TcpProxyProcessFromTarget(conn)
// 		}
// 	}()

// 	return ln, stop, nil
// }

// // StopProxy stops the listener by closing the stop channel and listener.
// // It's safe to call even if stop is nil.
// func StopProxy(stop chan struct{}, ln net.Listener) {
// 	if stop != nil {
// 		close(stop)
// 	}
// 	if ln != nil {
// 		_ = ln.Close()
// 	}
// }
