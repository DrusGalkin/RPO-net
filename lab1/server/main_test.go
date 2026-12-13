package main

import (
	"bufio"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRealTCPAllowAndDeny(t *testing.T) {
	for _, tc := range []struct{ name, ips, want string }{{"allow", "127.0.0.1", "OK: hello"}, {"deny", "192.0.2.1", "DENIED:"}} {
		t.Run(tc.name, func(t *testing.T) {
			ips, err := parseAllowlist(tc.ips)
			if err != nil {
				t.Fatal(err)
			}
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			done := make(chan error, 1)
			go func() { done <- serve(ln, ips) }()
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					c, e := net.DialTimeout("tcp", ln.Addr().String(), time.Second)
					if e != nil {
						t.Error(e)
						return
					}
					defer c.Close()
					c.SetDeadline(time.Now().Add(time.Second))
					if tc.name == "allow" {
						c.Write([]byte("hello\n"))
					}
					s, e := bufio.NewReader(c).ReadString('\n')
					if e != nil || !strings.HasPrefix(s, tc.want) {
						t.Errorf("response=%q err=%v", s, e)
					}
				}()
			}
			wg.Wait()
			ln.Close()
			<-done
		})
	}
}
func TestInvalidAllowlist(t *testing.T) {
	if _, e := parseAllowlist("invalid"); e == nil {
		t.Fatal("invalid address accepted")
	}
}
