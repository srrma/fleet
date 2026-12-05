package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/collector"
	"app/models"
)

type ServiceActionResult struct {
	OK      bool   `json:"ok"`
	Output  string `json:"output"`
	Command string `json:"command"`
}

var safeServiceName = regexp.MustCompile(`^[A-Za-z0-9@:_.\-]+$`)

// ActOnService runs a start/stop/restart for one service over SSH, as
// fleet-hub did: sudo systemctl for systemd units, supervisorctl otherwise.
func ActOnService(ctx context.Context, pool *collector.Pool, service models.Service, action string) (ServiceActionResult, error) {
	if !safeServiceName.MatchString(service.Name) {
		return ServiceActionResult{}, errors.New("unsafe service name")
	}

	host, err := model.Find[models.Host](ctx, service.HostID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ServiceActionResult{}, errors.New("host not found")
		}
		return ServiceActionResult{}, err
	}

	command := ""
	if service.Manager == "systemd" {
		command = fmt.Sprintf("sudo -n systemctl %s %s", action, collector.ShellQuote(service.Name))
	} else {
		command = fmt.Sprintf("supervisorctl %s %s", action, collector.ShellQuote(service.Name))
	}

	result, err := pool.Exec(ctx, collector.EndpointFor(&host), command, collector.ExecOptions{Timeout: 30 * time.Second})
	if err != nil {
		return ServiceActionResult{}, err
	}

	return ServiceActionResult{
		OK:      result.ExitCode == 0,
		Output:  strings.TrimSpace(result.Stdout + "\n" + result.Stderr),
		Command: command,
	}, nil
}
