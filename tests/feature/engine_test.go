package feature_test

import (
	"bytes"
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

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/crypto/ssh"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

const engineFixture = "meta\thostname\ttestbox\n" +
	"meta\tos\tDebian GNU/Linux 13 (trixie)\n" +
	"meta\tkernel\t6.12.41\n" +
	"meta\tcores\t4\n" +
	"meta\tmem_total\t8000\n" +
	"meta\tmem_avail\t4000\n" +
	"meta\tswap_total\t1000\n" +
	"meta\tswap_free\t1000\n" +
	"meta\tcpu_total\t1000\n" +
	"meta\tcpu_idle\t900\n" +
	"meta\tload1\t0.25\n" +
	"meta\tnet_rx\t5000\n" +
	"meta\tnet_tx\t6000\n" +
	"meta\tuptime\t3600\n" +
	"meta\tmanager\tsystemd\n" +
	"meta\tts\t1733400000\n" +
	"disk\t/\t100000\t40000\t60000\n" +
	"unitfile\tcaddy.service\tenabled\n" +
	"unitfile\torphan.service\tdisabled\n" +
	"unit\tcaddy.service\tactive\trunning\n" +
	"unit\tsystemd-journald.service\tfailed\tfailed\n" +
	"unit\torphan.service\tinactive\tdead\n" +
	"super\tworker\tRUNNING\t4242\n"

const engineFixtureWithoutOrphan = "meta\thostname\ttestbox\n" +
	"meta\tos\tDebian GNU/Linux 13 (trixie)\n" +
	"meta\tmanager\tsystemd\n" +
	"meta\tts\t1733400010\n" +
	"disk\t/\t100000\t40000\t60000\n" +
	"unit\tcaddy.service\tactive\trunning\n" +
	"unit\tsystemd-journald.service\tfailed\tfailed\n" +
	"super\tworker\tRUNNING\t4242\n"

type fakeCollectorServer struct {
	mu      sync.Mutex
	output  string
	port    int64
	keyPath string
}

func (s *fakeCollectorServer) setOutput(output string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.output = output
}

func startFakeCollectorServer(t *testing.T, output string) *fakeCollectorServer {
	t.Helper()

	_, clientKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(clientKey)
	if err != nil {
		t.Fatal(err)
	}
	server := &fakeCollectorServer{output: output}
	server.keyPath = filepath.Join(t.TempDir(), "id_ed25519")
	keyBlock, err := ssh.MarshalPrivateKey(clientKey, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(server.keyPath, pem.EncodeToMemory(keyBlock), 0o600); err != nil {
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
			if bytes.Equal(key.Marshal(), signer.PublicKey().Marshal()) {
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
			go func() {
				_, chans, reqs, err := ssh.NewServerConn(conn, config)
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
					go server.handleSession(channel, sessionReqs)
				}
			}()
		}
	}()

	_, portStr, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	server.port, err = strconv.ParseInt(portStr, 10, 64)
	if err != nil {
		t.Fatal(err)
	}

	return server
}

func (s *fakeCollectorServer) handleSession(channel ssh.Channel, reqs <-chan *ssh.Request) {
	for req := range reqs {
		if req.Type != "exec" {
			req.Reply(false, nil)
			continue
		}
		req.Reply(true, nil)
		io.Copy(io.Discard, channel)

		s.mu.Lock()
		output := s.output
		s.mu.Unlock()
		io.WriteString(channel, output)

		channel.SendRequest("exit-status", false, ssh.Marshal(struct{ ExitCode uint32 }{0}))
		channel.Close()
		return
	}
}

func TestEngineCollectsHostAndSyncsServices(t *testing.T) {
	server := startFakeCollectorServer(t, engineFixture)
	client := tests.New(t)
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "testbox"
		h.Address = "127.0.0.1"
		h.Port = server.port
		h.Username = "tester"
		h.KeyPath = &server.keyPath
	})

	svc := services.From(client.Context())
	svc.Engine.CollectHost(client.Context(), host)

	client.AssertDatabaseHas("host_samples", db.Values{
		"host_id": host.ID, "ts": int64(1733400000), "mem_used": int64(4000),
		"disk_total": int64(100000), "uptime_s": int64(3600),
	})
	client.AssertDatabaseHas("services", db.Values{
		"host_id": host.ID, "name": "caddy.service", "state": "running", "hidden": false,
	})
	client.AssertDatabaseHas("services", db.Values{
		"host_id": host.ID, "name": "systemd-journald.service", "state": "failed", "hidden": true,
	})
	client.AssertDatabaseHas("services", db.Values{
		"host_id": host.ID, "name": "orphan.service", "state": "stopped", "enabled": false,
	})
	client.AssertDatabaseHas("services", db.Values{
		"host_id": host.ID, "manager": "supervisor", "name": "worker", "state": "running",
	})

	updated, err := model.Find[models.Host](client.Context(), host.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.OS == nil || *updated.OS != "Debian GNU/Linux 13 (trixie)" {
		t.Errorf("OS = %v", updated.OS)
	}
	if updated.LastOkAt == nil || updated.LastOkAt.Unix() != 1733400000 {
		t.Errorf("LastOkAt = %v, want fixture ts", updated.LastOkAt)
	}
	if updated.LastError != nil {
		t.Errorf("LastError = %v, want nil", *updated.LastError)
	}
	if updated.Manager != "systemd" {
		t.Errorf("Manager = %q, want systemd", updated.Manager)
	}

	serviceSamples := func() int {
		n, err := model.Query[models.ServiceSample]().Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got := serviceSamples(); got != 4 {
		t.Fatalf("service_samples = %d, want 4 first-seen samples", got)
	}

	// Second collect with unchanged states adds host samples but no new
	// service samples.
	svc.Engine.CollectHost(client.Context(), host)
	if got := serviceSamples(); got != 4 {
		t.Errorf("service_samples after unchanged collect = %d, want 4", got)
	}

	// A vanished unit is deleted on the next sync.
	server.setOutput(engineFixtureWithoutOrphan)
	svc.Engine.CollectHost(client.Context(), host)
	client.AssertDatabaseMissing("services", db.Values{"host_id": host.ID, "name": "orphan.service"})

	// Unreachable hosts record the error instead of failing the collect.
	missingKey := "/nonexistent/id_ed25519"
	broken := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "brokenbox"
		h.Address = "127.0.0.1"
		h.Port = server.port
		h.Username = "tester"
		h.KeyPath = &missingKey
	})
	svc.Engine.CollectHost(client.Context(), broken)

	brokenUpdated, err := model.Find[models.Host](client.Context(), broken.ID)
	if err != nil {
		t.Fatal(err)
	}
	if brokenUpdated.LastError == nil || !strings.Contains(*brokenUpdated.LastError, "ssh key") {
		t.Errorf("LastError = %v, want ssh key error", brokenUpdated.LastError)
	}
	client.AssertDatabaseMissing("host_samples", db.Values{"host_id": broken.ID})
}

func TestEnginePruneDeletesOldSamples(t *testing.T) {
	client := tests.New(t)
	host := client.Create(factories.Host)
	now := date.Now(client.Context())

	oldHostSample := client.Create(factories.HostSample, func(s *models.HostSample) {
		s.HostID = host.ID
		s.TS = now.AddDate(0, 0, -30).Unix()
	})
	newHostSample := client.Create(factories.HostSample, func(s *models.HostSample) {
		s.HostID = host.ID
		s.TS = now.AddDate(0, 0, -1).Unix()
	})
	service := client.Create(factories.Service, func(s *models.Service) {
		s.HostID = host.ID
	})
	oldServiceSample := client.Create(factories.ServiceSample, func(s *models.ServiceSample) {
		s.ServiceID = service.ID
		s.TS = now.AddDate(0, 0, -30).Unix()
	})
	newServiceSample := client.Create(factories.ServiceSample, func(s *models.ServiceSample) {
		s.ServiceID = service.ID
		s.TS = now.AddDate(0, 0, -1).Unix()
	})

	svc := services.From(client.Context())
	if err := svc.Engine.Prune(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("host_samples", db.Values{"id": oldHostSample.ID})
	client.AssertDatabaseHas("host_samples", db.Values{"id": newHostSample.ID})
	client.AssertDatabaseMissing("service_samples", db.Values{"id": oldServiceSample.ID})
	client.AssertDatabaseHas("service_samples", db.Values{"id": newServiceSample.ID})
}

func TestEngineTickCollectsDueHosts(t *testing.T) {
	client := tests.New(t)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, portStr, _ := net.SplitHostPort(listener.Addr().String())
	listener.Close()
	closedPort, err := strconv.ParseInt(portStr, 10, 64)
	if err != nil {
		t.Fatal(err)
	}

	missingKey := "/nonexistent/id_ed25519"
	host := client.Create(factories.Host, func(h *models.Host) {
		h.Name = "tickbox"
		h.Address = "127.0.0.1"
		h.Port = closedPort
		h.Username = "tester"
		h.KeyPath = &missingKey
	})

	if err := client.Tick("engine"); err != nil {
		t.Fatal(err)
	}

	updated, err := model.Find[models.Host](client.Context(), host.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LastError == nil {
		t.Fatal("expected the tick to record a collection error")
	}
}
