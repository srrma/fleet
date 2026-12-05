package collector_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/ssh"

	"app/collector"
	"app/models"
	"app/tests"
)

const sshFixtureOutput = "meta\thostname\ttestbox\nmeta\tts\t1733400001\nunit\tcaddy.service\tactive\trunning\n"

// startTestSSHServer launches an in-process SSH server that answers exec
// requests with canned output, and returns a pool that dials it plus the
// endpoint to reach it.
func startTestSSHServer(t *testing.T) (*collector.Pool, collector.Endpoint) {
	t.Helper()

	_, clientKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clientSigner, err := ssh.NewSignerFromKey(clientKey)
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(t.TempDir(), "id_ed25519")
	keyBlock, err := ssh.MarshalPrivateKey(clientKey, "")
	if err != nil {
		t.Fatal(err)
	}
	keyBytes := pem.EncodeToMemory(keyBlock)
	if err := os.WriteFile(keyPath, keyBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	_, hostKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hostSigner, err := ssh.NewSignerFromKey(hostKey)
	if err != nil {
		t.Fatal(err)
	}

	config := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if bytes.Equal(key.Marshal(), clientSigner.PublicKey().Marshal()) {
				return nil, nil
			}
			return nil, fmt.Errorf("unknown key")
		},
	}
	config.AddHostKey(hostSigner)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go handleTestConn(conn, config)
		}
	}()

	_, portStr, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseInt(portStr, 10, 64)
	if err != nil {
		t.Fatal(err)
	}

	pool := collector.NewPool(keyPath)
	t.Cleanup(pool.Close)

	return pool, collector.Endpoint{
		ID:       7,
		Address:  "127.0.0.1",
		Port:     port,
		Username: "tester",
		KeyPath:  &keyPath,
	}
}

func handleTestConn(netConn net.Conn, config *ssh.ServerConfig) {
	_, chans, reqs, err := ssh.NewServerConn(netConn, config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)

	for ch := range chans {
		if ch.ChannelType() != "session" {
			ch.Reject(ssh.UnknownChannelType, "only sessions")
			continue
		}
		channel, sessionReqs, err := ch.Accept()
		if err != nil {
			continue
		}
		go handleTestSession(channel, sessionReqs)
	}
}

func handleTestSession(channel ssh.Channel, reqs <-chan *ssh.Request) {
	for req := range reqs {
		if req.Type != "exec" {
			req.Reply(false, nil)
			continue
		}
		var payload struct{ Value string }
		if err := ssh.Unmarshal(req.Payload, &payload); err != nil {
			req.Reply(false, nil)
			return
		}
		req.Reply(true, nil)
		// Consume stdin to EOF first, like a remote shell reading `bash -s`
		// would, so the client never races our close while still sending...
		io.Copy(io.Discard, channel)

		exitCode := uint32(0)
		switch {
		case strings.Contains(payload.Value, "bash -s"):
			io.WriteString(channel, sshFixtureOutput)
		case strings.Contains(payload.Value, "exit 3"):
			io.WriteString(channel.Stderr(), "oops\n")
			exitCode = 3
		default:
			io.WriteString(channel, "ran: "+payload.Value+"\n")
		}
		channel.SendRequest("exit-status", false, ssh.Marshal(struct{ ExitCode uint32 }{exitCode}))
		channel.Close()
		return
	}
}

func TestPoolExecRunsCommand(t *testing.T) {
	pool, endpoint := startTestSSHServer(t)

	result, err := pool.Exec(context.Background(), endpoint, "echo hi", collector.ExecOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Stdout != "ran: echo hi\n" || result.ExitCode != 0 {
		t.Errorf("result = %+v", result)
	}

	// Second exec reuses the pooled connection.
	result, err = pool.Exec(context.Background(), endpoint, "echo again", collector.ExecOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Stdout != "ran: echo again\n" {
		t.Errorf("second result = %+v", result)
	}
}

func TestPoolExecReturnsNonZeroExit(t *testing.T) {
	pool, endpoint := startTestSSHServer(t)

	result, err := pool.Exec(context.Background(), endpoint, "exit 3", collector.ExecOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 3 || result.Stderr != "oops\n" {
		t.Errorf("result = %+v, want code 3 and stderr oops", result)
	}
}

func TestPoolExecConcurrent(t *testing.T) {
	pool, endpoint := startTestSSHServer(t)

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			command := fmt.Sprintf("echo %d", n)
			result, err := pool.Exec(context.Background(), endpoint, command, collector.ExecOptions{})
			if err != nil {
				t.Error(err)
				return
			}
			if want := "ran: " + command + "\n"; result.Stdout != want {
				t.Errorf("result = %q, want %q", result.Stdout, want)
			}
		}(i)
	}
	wg.Wait()
}

func TestPoolExecWrongKeyFails(t *testing.T) {
	pool, endpoint := startTestSSHServer(t)

	_, otherKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherBlock, err := ssh.MarshalPrivateKey(otherKey, "")
	if err != nil {
		t.Fatal(err)
	}
	otherBytes := pem.EncodeToMemory(otherBlock)
	otherPath := filepath.Join(t.TempDir(), "wrong")
	if err := os.WriteFile(otherPath, otherBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	endpoint.KeyPath = &otherPath

	if _, err := pool.Exec(context.Background(), endpoint, "echo hi", collector.ExecOptions{}); err == nil {
		t.Fatal("expected auth failure with wrong key")
	}
}

func TestCollectRunsScriptOverSSH(t *testing.T) {
	pool, endpoint := startTestSSHServer(t)
	client := tests.New(t)

	host := models.Host{
		ID:       endpoint.ID,
		Name:     "testbox",
		Address:  endpoint.Address,
		Port:     endpoint.Port,
		Username: endpoint.Username,
		KeyPath:  endpoint.KeyPath,
	}

	snap, err := collector.Collect(client.Context(), pool, host)
	if err != nil {
		t.Fatal(err)
	}
	if snap.TS != 1733400001 || snap.Meta["hostname"] != "testbox" {
		t.Errorf("snap = %+v", snap)
	}
	if len(snap.Units) != 1 || snap.Units[0].Name != "caddy.service" {
		t.Errorf("units = %+v", snap.Units)
	}
}
