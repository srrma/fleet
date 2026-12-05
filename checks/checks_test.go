package checks

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"app/models"
)

func TestRunHTTP(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "hello fleet")
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ok", http.StatusFound)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	run := func(path string, mutate func(*models.Check)) Result {
		check := models.Check{Type: "http", Target: server.URL + path, Method: "GET", TimeoutS: 5}
		if mutate != nil {
			mutate(&check)
		}
		return Run(context.Background(), check, nil)
	}

	if got := run("/ok", func(c *models.Check) { c.ExpectBody = "fleet" }); !got.OK || got.Detail != "HTTP 200" || got.LatencyMS == nil {
		t.Errorf("ok+body = %+v", got)
	}
	if got := run("/ok", func(c *models.Check) { c.ExpectBody = "missing" }); got.OK || got.Detail != "HTTP 200 · body mismatch" {
		t.Errorf("body mismatch = %+v", got)
	}
	if got := run("/status", func(c *models.Check) { c.ExpectStatus = "200,418" }); !got.OK {
		t.Errorf("expect_status list = %+v, want ok on 418", got)
	}
	if got := run("/status", nil); got.OK || got.Detail != "HTTP 418" {
		t.Errorf("default status = %+v, want failure on 418", got)
	}
	if got := run("/redirect", nil); !got.OK {
		t.Errorf("redirect = %+v, want ok after following", got)
	}
	if got := run("/ok", func(c *models.Check) { c.Method = "HEAD" }); !got.OK {
		t.Errorf("HEAD = %+v, want ok", got)
	}
}

func TestRunHTTPUnreachable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()

	got := Run(context.Background(), models.Check{
		Type: "http", Target: "http://" + addr + "/", Method: "GET", TimeoutS: 5,
	}, nil)
	if got.OK || got.LatencyMS != nil || got.Detail == "" {
		t.Errorf("unreachable = %+v, want failure with nil latency and a detail", got)
	}
}

func TestRunTCP(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	got := Run(context.Background(), models.Check{Type: "tcp", Target: listener.Addr().String(), TimeoutS: 5}, nil)
	if !got.OK || got.LatencyMS == nil {
		t.Errorf("open port = %+v", got)
	}

	closed := models.Check{Type: "tcp", Target: addrOfClosedPort(t), TimeoutS: 5}
	got = Run(context.Background(), closed, nil)
	if got.OK || got.LatencyMS == nil {
		t.Errorf("closed port = %+v, want failure with measured latency", got)
	}

	got = Run(context.Background(), models.Check{Type: "tcp", Target: "  ", TimeoutS: 5}, nil)
	if got.OK || got.Detail != "invalid target" {
		t.Errorf("blank target = %+v", got)
	}
}

func addrOfClosedPort(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()
	return addr
}

func TestRunDNS(t *testing.T) {
	got := Run(context.Background(), models.Check{Type: "dns", Target: "localhost", TimeoutS: 5}, nil)
	if !got.OK || got.Detail == "" {
		t.Errorf("localhost = %+v, want ok with addresses", got)
	}
}

func TestRunCertRejectsPlainTCP(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	got := Run(context.Background(), models.Check{Type: "cert", Target: listener.Addr().String(), TimeoutS: 5}, nil)
	if got.OK || got.Detail == "" {
		t.Errorf("plain tcp cert check = %+v, want failure", got)
	}
}

func TestExpiryDays(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cases := map[time.Duration]int{
		36 * time.Hour:      1,
		12 * time.Hour:      0,
		-1 * time.Hour:      -1,
		24 * 30 * time.Hour: 30,
	}
	for delta, want := range cases {
		if got := expiryDays(now.Add(delta), now); got != want {
			t.Errorf("expiryDays(%v) = %d, want %d", delta, got, want)
		}
	}
}

func TestRunPingNeedsHost(t *testing.T) {
	got := Run(context.Background(), models.Check{Type: "ping", Target: "127.0.0.1", TimeoutS: 5}, nil)
	if got.OK || got.Detail != "ping check needs a host" {
		t.Errorf("ping without host = %+v", got)
	}
}

func TestRunUnknownType(t *testing.T) {
	got := Run(context.Background(), models.Check{Type: "carrier-pigeon"}, nil)
	if got.OK || got.Detail != "unknown check type carrier-pigeon" {
		t.Errorf("unknown = %+v", got)
	}
}

func TestSplitHostPort(t *testing.T) {
	cases := []struct {
		target string
		host   string
		port   int64
		ok     bool
	}{
		{"example.com", "example.com", 80, true},
		{"example.com:8443", "example.com", 8443, true},
		{"[::1]:443", "::1", 443, true},
		{"[::1]", "::1", 80, true},
		{"::1", "::1", 80, true},
		{"example.com:notaport", "example.com:notaport", 80, true},
		{"", "", 0, false},
		{"[::1", "", 0, false},
	}
	for _, tc := range cases {
		host, port, ok := splitHostPort(tc.target, 80)
		if host != tc.host || port != tc.port || ok != tc.ok {
			t.Errorf("splitHostPort(%q) = %q, %d, %v; want %q, %d, %v", tc.target, host, port, ok, tc.host, tc.port, tc.ok)
		}
	}
}
