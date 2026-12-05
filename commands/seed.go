package commands

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
)

type seedPayload struct {
	Hosts []struct {
		Name     string  `json:"name"`
		Address  string  `json:"address"`
		Port     int64   `json:"port"`
		Username string  `json:"username"`
		KeyPath  *string `json:"key_path"`
		Tags     string  `json:"tags"`
		Notes    string  `json:"notes"`
	} `json:"hosts"`
	Checks []struct {
		Name         string `json:"name"`
		Type         string `json:"type"`
		Target       string `json:"target"`
		Host         string `json:"host"`
		IntervalS    int64  `json:"interval_s"`
		TimeoutS     int64  `json:"timeout_s"`
		ExpectStatus string `json:"expect_status"`
	} `json:"checks"`
	Apps []struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Icon        string   `json:"icon"`
		Services    []string `json:"services"`
	} `json:"apps"`
}

// Seed imports hosts, checks, and apps from a JSON file: fleet seed <file.json>
type Seed struct{}

func (*Seed) Name() string        { return "seed" }
func (*Seed) Description() string { return "Import hosts, checks, and apps from a JSON file" }

func (*Seed) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "FILE", Description: "Seed JSON file", Required: true},
	}
}

func (*Seed) Run(ctx context.Context, c *console.Console) error {
	data, err := os.ReadFile(c.Args[0])
	if err != nil {
		return err
	}

	var payload seedPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	for _, h := range payload.Hosts {
		if _, err := model.Query[models.Host]().WhereEq("name", h.Name).First(ctx); err == nil {
			c.Line("host: " + h.Name)
			continue
		}
		port := h.Port
		if port == 0 {
			port = 22
		}
		host := models.Host{
			Name:     h.Name,
			Address:  h.Address,
			Port:     port,
			Username: h.Username,
			KeyPath:  h.KeyPath,
			Tags:     h.Tags,
			Notes:    h.Notes,
			Enabled:  true,
			Manager:  "systemd",
		}
		if err := model.Create(ctx, &host); err != nil {
			return err
		}
		c.Line("host: " + h.Name)
	}

	hostIDByName := func(name string) *int64 {
		if name == "" {
			return nil
		}
		host, err := model.Query[models.Host]().WhereEq("name", name).First(ctx)
		if err != nil {
			return nil
		}

		return &host.ID
	}

	for _, checkInput := range payload.Checks {
		interval := checkInput.IntervalS
		if interval == 0 {
			interval = 60
		}
		timeout := checkInput.TimeoutS
		if timeout == 0 {
			timeout = 8
		}
		check := models.Check{
			Name:         checkInput.Name,
			HostID:       hostIDByName(checkInput.Host),
			Type:         checkInput.Type,
			Target:       checkInput.Target,
			Method:       "GET",
			ExpectStatus: checkInput.ExpectStatus,
			IntervalS:    interval,
			TimeoutS:     timeout,
			Enabled:      true,
			Grp:          "services",
		}
		if err := model.Create(ctx, &check); err != nil {
			return err
		}
		c.Line("check: " + check.Name)
	}

	for _, appInput := range payload.Apps {
		app, err := model.Query[models.App]().WhereEq("name", appInput.Name).First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			icon := appInput.Icon
			if icon == "" {
				icon = "box"
			}
			app = models.App{Name: appInput.Name, Description: appInput.Description, Icon: icon}
			if err := model.Create(ctx, &app); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		for position, full := range appInput.Services {
			serviceID := findSeedServiceID(ctx, full)
			if serviceID == 0 {
				c.Linef("  (missing service, skipped): %s", full)
				continue
			}
			if _, err := model.Query[models.AppService]().
				WhereEq("app_id", app.ID).
				WhereEq("service_id", serviceID).
				First(ctx); err == nil {
				continue
			}
			link := models.AppService{AppID: app.ID, ServiceID: serviceID, Position: int64(position)}
			if err := model.Create(ctx, &link); err != nil {
				return err
			}
		}
		c.Line("app: " + app.Name)
	}

	c.Line("seed done")

	return nil
}

func findSeedServiceID(ctx context.Context, full string) int64 {
	hostName, unit, hasHost := strings.Cut(full, "/")
	if !hasHost {
		hostName, unit = "", full
	}

	if hostName != "" {
		host, err := model.Query[models.Host]().WhereEq("name", hostName).First(ctx)
		if err != nil {
			return 0
		}
		service, err := model.Query[models.Service]().
			WhereEq("host_id", host.ID).
			WhereEq("name", unit).
			First(ctx)
		if err != nil {
			return 0
		}

		return service.ID
	}

	service, err := model.Query[models.Service]().WhereEq("name", unit).First(ctx)
	if err != nil {
		return 0
	}

	return service.ID
}
