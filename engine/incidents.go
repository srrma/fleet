package engine

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type incidentInput struct {
	checkID   *int64
	serviceID *int64
	kind      string
	cause     string
}

func (e *Engine) openIncident(ctx context.Context, input incidentInput) (int64, error) {
	query := model.Query[models.Incident]().WhereEq("state", "open").WhereEq("kind", input.kind)
	if input.checkID != nil {
		query = query.WhereEq("check_id", *input.checkID)
	} else if input.serviceID != nil {
		query = query.WhereEq("service_id", *input.serviceID)
	}

	existing, err := query.First(ctx)
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	incident := models.Incident{
		CheckID:   input.checkID,
		ServiceID: input.serviceID,
		Kind:      input.kind,
		Cause:     input.cause,
		StartedAt: date.Now(ctx),
		State:     "open",
	}
	if err := model.Create(ctx, &incident); err != nil {
		return 0, err
	}

	e.hub.Broadcast("incident", incident)

	return incident.ID, nil
}

func (e *Engine) resolveIncidents(ctx context.Context, checkID, serviceID *int64) ([]int64, error) {
	query := model.Query[models.Incident]().WhereEq("state", "open")
	if checkID != nil {
		query = query.WhereEq("check_id", *checkID)
	} else if serviceID != nil {
		query = query.WhereEq("service_id", *serviceID)
	}

	rows, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(rows))
	for i := range rows {
		now := date.Now(ctx)
		rows[i].State = "resolved"
		rows[i].ResolvedAt = &now
		if err := model.Save(ctx, &rows[i]); err != nil {
			return ids, err
		}

		e.hub.Broadcast("incident", rows[i])
		ids = append(ids, rows[i].ID)
	}

	return ids, nil
}
