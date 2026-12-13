package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"strings"
	"time"
)

func parseAllowlist(raw string) (map[netip.Addr]bool, error) {
	allowed := make(map[netip.Addr]bool)
	for _, s := range strings.Split(raw, ",") {
		ip, err := netip.ParseAddr(strings.TrimSpace(s))
		if err != nil {
			return nil, fmt.Errorf("invalid allowed IP %q: %w", s, err)
		}
		allowed[ip.Unmap()] = true
	}
	return allowed, nil
}

// Trust the peer address supplied by TCP, never an address in a client message.
func handle(c net.Conn, allowed map[netip.Addr]bool) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(30 * time.Second))
	peer, err := netip.ParseAddrPort(c.RemoteAddr().String())
	if err != nil || !allowed[peer.Addr().Unmap()] {
		fmt.Fprintln(c, "DENIED: IP is not allowed")
		return
	}
	scanner := bufio.NewScanner(c)
	for scanner.Scan() {
		if _, err := fmt.Fprintln(c, "OK: "+scanner.Text()); err != nil {
			return
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("read from %s: %v", c.RemoteAddr(), err)
	}
}

func serve(ln net.Listener, allowed map[netip.Addr]bool) error {
	for {
		c, err := ln.Accept()
		if err != nil {
			return err
		}
		go handle(c, allowed)
	}
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
func main() {
	allowed, err := parseAllowlist(env("ALLOW_IPS", "127.0.0.1,::1"))
	if err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp", env("TCP_ADDR", "127.0.0.1:9000"))
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	log.Printf("TCP server: %s", ln.Addr())
	if err := serve(ln, allowed); err != nil {
		log.Fatal(err)
	}
}
