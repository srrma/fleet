package format

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type OverviewChecks struct {
	Total int         `json:"total"`
	Up    int         `json:"up"`
	Down  int         `json:"down"`
	List  []CheckView `json:"list"`
}

type OverviewApp struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	URL         string `json:"url"`
	CreatedAt   int64  `json:"created_at"`
}

type OverviewView struct {
	Hosts       []HostView     `json:"hosts"`
	Services    map[string]int `json:"services"`
	Checks      OverviewChecks `json:"checks"`
	Incidents   []IncidentView `json:"incidents"`
	Apps        []OverviewApp  `json:"apps"`
	Activity    []AuditView    `json:"activity"`
	GeneratedAt int64          `json:"generated_at"`
}

func Overview(ctx context.Context) (OverviewView, error) {
	hosts, err := Hosts(ctx)
	if err != nil {
		return OverviewView{}, err
	}

	serviceRows, err := model.Query[models.Service]().WhereEq("hidden", false).Get(ctx)
	if err != nil {
		return OverviewView{}, err
	}
	serviceCounts := map[string]int{"running": 0, "stopped": 0, "failed": 0, "other": 0}
	for _, row := range serviceRows {
		switch row.State {
		case "running", "stopped", "failed":
			serviceCounts[row.State]++
		default:
			serviceCounts["other"]++
		}
	}

	checks, err := Checks(ctx)
	if err != nil {
		return OverviewView{}, err
	}
	up, down := 0, 0
	for _, check := range checks {
		if check.LastOK != nil && *check.LastOK {
			up++
		} else if check.LastOK != nil {
			down++
		}
	}

	incidents, err := Incidents(ctx, "open", 20)
	if err != nil {
		return OverviewView{}, err
	}

	appRows, err := model.Query[models.App]().OrderBy("name").Get(ctx)
	if err != nil {
		return OverviewView{}, err
	}
	apps := make([]OverviewApp, 0, len(appRows))
	for _, row := range appRows {
		apps = append(apps, OverviewApp{
			ID: row.ID, Name: row.Name, Description: row.Description,
			Icon: row.Icon, URL: row.URL, CreatedAt: unix(row.CreatedAt),
		})
	}

	activity, err := Audit(ctx, 12)
	if err != nil {
		return OverviewView{}, err
	}

	return OverviewView{
		Hosts:    hosts,
		Services: serviceCounts,
		Checks: OverviewChecks{
			Total: len(checks), Up: up, Down: down, List: checks,
		},
		Incidents:   incidents,
		Apps:        apps,
		Activity:    activity,
		GeneratedAt: date.Now(ctx).Unix(),
	}, nil
}
