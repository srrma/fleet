package collector

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"app/models"
)

// Endpoint is the SSH dial target for one host, decoupled from its model row
// so tests can dial a throwaway server.
type Endpoint struct {
	ID       int64
	Address  string
	Port     int64
	Username string
	KeyPath  *string
}

func EndpointFor(host *models.Host) Endpoint {
	return Endpoint{
		ID:       host.ID,
		Address:  host.Address,
		Port:     host.Port,
		Username: host.Username,
		KeyPath:  host.KeyPath,
	}
}

type ExecOptions struct {
	Timeout time.Duration
	Input   string
}

type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type poolEntry struct {
	client     *ssh.Client
	connecting chan struct{}
	err        error
}

// Pool keeps one SSH connection per host, dialing on demand and sharing an
// in-flight dial between concurrent callers.
type Pool struct {
	mu         sync.Mutex
	entries    map[int64]*poolEntry
	defaultKey string
}

func NewPool(defaultKey string) *Pool {
	return &Pool{entries: map[int64]*poolEntry{}, defaultKey: defaultKey}
}

func (p *Pool) Exec(ctx context.Context, host Endpoint, command string, opts ExecOptions) (ExecResult, error) {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	client, err := p.clientFor(ctx, host)
	if err != nil {
		return ExecResult{}, err
	}

	session, err := client.NewSession()
	if err != nil {
		p.Invalidate(host.ID)
		return ExecResult{}, fmt.Errorf("ssh session on %s: %w", host.Address, err)
	}
	defer session.Close()

	if opts.Input != "" {
		session.Stdin = strings.NewReader(opts.Input)
	}
	stdout := &limitedWriter{limit: 2_000_000}
	stderr := &limitedWriter{limit: 200_000}
	session.Stdout = stdout
	session.Stderr = stderr

	done := make(chan error, 1)
	go func() { done <- session.Run(command) }()

	select {
	case <-ctx.Done():
		p.Invalidate(host.ID)
		return ExecResult{}, fmt.Errorf("ssh exec on %s: %w", host.Address, ctx.Err())
	case err := <-done:
		result := ExecResult{Stdout: stdout.String(), Stderr: stderr.String()}
		if err == nil {
			return result, nil
		}
		var exitErr *ssh.ExitError
		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitStatus()
			return result, nil
		}
		p.Invalidate(host.ID)
		return ExecResult{}, fmt.Errorf("ssh exec on %s: %w", host.Address, err)
	}
}

// Invalidate drops the pooled connection for a host, if any.
func (p *Pool) Invalidate(hostID int64) {
	p.mu.Lock()
	entry := p.entries[hostID]
	if entry == nil {
		p.mu.Unlock()
		return
	}
	delete(p.entries, hostID)
	client := entry.client
	entry.client = nil
	p.mu.Unlock()

	if client != nil {
		client.Close()
	}
}

func (p *Pool) Close() {
	p.mu.Lock()
	clients := make([]*ssh.Client, 0, len(p.entries))
	for id, entry := range p.entries {
		if entry.client != nil {
			clients = append(clients, entry.client)
			entry.client = nil
		}
		delete(p.entries, id)
	}
	p.mu.Unlock()

	for _, client := range clients {
		client.Close()
	}
}

func (p *Pool) clientFor(ctx context.Context, host Endpoint) (*ssh.Client, error) {
	for {
		p.mu.Lock()
		entry := p.entries[host.ID]
		if entry != nil && entry.client != nil {
			client := entry.client
			p.mu.Unlock()
			return client, nil
		}
		if entry != nil && entry.connecting != nil {
			connecting := entry.connecting
			p.mu.Unlock()
			select {
			case <-connecting:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			p.mu.Lock()
			if entry.client != nil {
				client := entry.client
				p.mu.Unlock()
				return client, nil
			}
			err := entry.err
			p.mu.Unlock()
			if err != nil {
				return nil, err
			}
			continue
		}
		if entry == nil {
			entry = &poolEntry{}
			p.entries[host.ID] = entry
		}
		connecting := make(chan struct{})
		entry.connecting = connecting
		entry.err = nil
		p.mu.Unlock()

		client, err := p.dial(ctx, host)

		p.mu.Lock()
		entry.connecting = nil
		entry.err = err
		if err == nil {
			entry.client = client
		} else {
			delete(p.entries, host.ID)
		}
		close(connecting)
		p.mu.Unlock()

		if err != nil {
			return nil, err
		}
		return client, nil
	}
}

func (p *Pool) dial(ctx context.Context, host Endpoint) (*ssh.Client, error) {
	key, err := os.ReadFile(keyPathFor(host.KeyPath, p.defaultKey))
	if err != nil {
		return nil, fmt.Errorf("reading ssh key for %s: %w", host.Address, err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("parsing ssh key for %s: %w", host.Address, err)
	}

	port := host.Port
	if port <= 0 {
		port = 22
	}
	config := &ssh.ClientConfig{
		User: host.Username,
		Auth: []ssh.AuthMethod{ssh.PublicKeys(signer)},
		// fleet-hub never verified host keys (tailnet/hosts are operator-known); keep parity...
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         12 * time.Second,
	}
	address := net.JoinHostPort(host.Address, strconv.FormatInt(port, 10))

	type dialResult struct {
		client *ssh.Client
		err    error
	}
	done := make(chan dialResult, 1)
	go func() {
		client, err := ssh.Dial("tcp", address, config)
		done <- dialResult{client, err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-done:
		if result.err != nil {
			return nil, fmt.Errorf("ssh dial %s: %w", address, result.err)
		}
		return result.client, nil
	}
}

func keyPathFor(keyPath *string, defaultKey string) string {
	raw := defaultKey
	if keyPath != nil && strings.TrimSpace(*keyPath) != "" {
		raw = strings.TrimSpace(*keyPath)
	}

	return expandHome(raw)
}

func expandHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}

	return path
}

// ShellQuote wraps a value in single quotes for a remote shell command.
func ShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

type limitedWriter struct {
	buf   bytes.Buffer
	limit int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if room := w.limit - w.buf.Len(); room > 0 {
		if len(p) > room {
			w.buf.Write(p[:room])
		} else {
			w.buf.Write(p)
		}
	}

	return len(p), nil
}

func (w *limitedWriter) String() string {
	return w.buf.String()
}
