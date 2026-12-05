package checks

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/collector"
	"app/models"
)

const userAgent = "fleet/0.1.0"

// Result is one check execution. LatencyMS is nil when no timing exists
// (for example a request that never connected), matching fleet-hub.
type Result struct {
	OK        bool
	LatencyMS *float64
	Detail    string
}

func Run(ctx context.Context, check models.Check, pool *collector.Pool) Result {
	switch check.Type {
	case "http":
		return runHTTP(ctx, check)
	case "tcp":
		return runTCP(check)
	case "dns":
		return runDNS(ctx, check)
	case "cert":
		return runCert(check)
	case "ping":
		return runPing(ctx, check, pool)
	default:
		return Result{Detail: fmt.Sprintf("unknown check type %s", check.Type)}
	}
}

func timeoutOf(check models.Check) time.Duration {
	if check.TimeoutS <= 0 {
		return 8 * time.Second
	}

	return time.Duration(check.TimeoutS) * time.Second
}

func elapsedMS(start time.Time) float64 {
	return float64(time.Since(start).Microseconds()) / 1000
}

func runHTTP(ctx context.Context, check models.Check) Result {
	method := http.MethodGet
	if strings.EqualFold(check.Method, "HEAD") {
		method = http.MethodHead
	}

	req, err := http.NewRequestWithContext(ctx, method, check.Target, nil)
	if err != nil {
		return failure(err)
	}
	req.Header.Set("User-Agent", userAgent)

	client := &http.Client{Timeout: timeoutOf(check)}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return failure(err)
	}
	defer resp.Body.Close()
	latency := elapsedMS(start)

	var body string
	if method != http.MethodHead {
		data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err != nil {
			return failure(err)
		}
		body = string(data)
	}

	accepted := map[int]bool{}
	for _, part := range strings.Split(check.ExpectStatus, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
			accepted[n] = true
		}
	}
	okStatus := resp.StatusCode >= 200 && resp.StatusCode < 400
	if len(accepted) > 0 {
		okStatus = accepted[resp.StatusCode]
	}
	bodyOK := check.ExpectBody == "" || strings.Contains(body, check.ExpectBody)

	detail := fmt.Sprintf("HTTP %d", resp.StatusCode)
	if !bodyOK {
		detail += " · body mismatch"
	}

	return Result{
		OK:        okStatus && bodyOK,
		LatencyMS: &latency,
		Detail:    detail,
	}
}

func runTCP(check models.Check) Result {
	host, port, ok := splitHostPort(check.Target, 80)
	if !ok {
		return Result{Detail: "invalid target"}
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.FormatInt(port, 10)), timeoutOf(check))
	latency := elapsedMS(start)
	if err != nil {
		return Result{LatencyMS: &latency, Detail: truncate(err.Error(), 300)}
	}
	conn.Close()

	return Result{
		OK:        true,
		LatencyMS: &latency,
		Detail:    fmt.Sprintf("connected to %s:%d", host, port),
	}
}

func runDNS(ctx context.Context, check models.Check) Result {
	start := time.Now()
	addrs, err := net.DefaultResolver.LookupHost(ctx, strings.TrimSpace(check.Target))
	if err != nil {
		return failure(err)
	}
	latency := elapsedMS(start)

	detail := ""
	if len(addrs) > 0 {
		shown := addrs
		if len(shown) > 3 {
			shown = shown[:3]
		}
		detail = strings.Join(shown, ", ")
	}

	return Result{
		OK:        len(addrs) > 0,
		LatencyMS: &latency,
		Detail:    detail,
	}
}

func runCert(check models.Check) Result {
	host, port, ok := splitHostPort(check.Target, 443)
	if !ok {
		return Result{Detail: "invalid target"}
	}

	warnDays := 14
	if n, err := strconv.Atoi(strings.TrimSpace(check.ExpectStatus)); err == nil && n != 0 {
		warnDays = n
	}

	dialer := &net.Dialer{Timeout: timeoutOf(check)}
	start := time.Now()
	conn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(host, strconv.FormatInt(port, 10)), &tls.Config{ServerName: host})
	if err != nil {
		return Result{LatencyMS: ptrFloat(elapsedMS(start)), Detail: truncate(err.Error(), 300)}
	}
	defer conn.Close()
	latency := elapsedMS(start)

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return Result{LatencyMS: &latency, Detail: "no certificate"}
	}

	days := expiryDays(certs[0].NotAfter, time.Now())
	return Result{
		OK:        days > 0,
		LatencyMS: &latency,
		Detail:    fmt.Sprintf("expires in %dd (warn < %dd)", days, warnDays),
	}
}

func expiryDays(notAfter, now time.Time) int {
	return int(math.Floor(notAfter.Sub(now).Hours() / 24))
}

func runPing(ctx context.Context, check models.Check, pool *collector.Pool) Result {
	if check.HostID == nil {
		return Result{Detail: "ping check needs a host"}
	}

	host, err := model.Query[models.Host]().WhereEq("id", *check.HostID).First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Result{Detail: "host not found"}
		}
		return failure(err)
	}

	start := time.Now()
	result, err := pool.Exec(ctx, collector.EndpointFor(&host), "ping -c 1 -W 2 "+collector.ShellQuote(check.Target), collector.ExecOptions{Timeout: 8 * time.Second})
	if err != nil {
		return failure(err)
	}
	latency := elapsedMS(start)

	detail := "reachable"
	if result.ExitCode != 0 {
		detail = truncate(strings.TrimSpace(result.Stdout+result.Stderr), 200)
		if detail == "" {
			detail = "unreachable"
		}
	}

	return Result{
		OK:        result.ExitCode == 0,
		LatencyMS: &latency,
		Detail:    detail,
	}
}

func failure(err error) Result {
	return Result{Detail: truncate(err.Error(), 300)}
}

func splitHostPort(target string, fallbackPort int64) (string, int64, bool) {
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return "", 0, false
	}
	if strings.HasPrefix(trimmed, "[") {
		end := strings.Index(trimmed, "]")
		if end < 0 {
			return "", 0, false
		}
		host := trimmed[1:end]
		port := fallbackPort
		if rest := trimmed[end+1:]; strings.HasPrefix(rest, ":") {
			if n, err := strconv.ParseInt(rest[1:], 10, 64); err == nil {
				port = n
			}
		}
		return host, port, true
	}
	if idx := strings.LastIndex(trimmed, ":"); idx >= 0 && strings.Index(trimmed, ":") == idx {
		if n, err := strconv.ParseInt(trimmed[idx+1:], 10, 64); err == nil {
			return trimmed[:idx], n, true
		}
	}

	return trimmed, fallbackPort, true
}

func ptrFloat(v float64) *float64 {
	return &v
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}

	return string(runes[:maxRunes])
}
