package commands

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	laravel "go.laravel.com"

	"app/models"
)

// Passwd sets (or creates) an operator account password: fleet passwd [username]
type Passwd struct{}

func (*Passwd) Name() string        { return "passwd" }
func (*Passwd) Description() string { return "Set an operator account password" }

func (*Passwd) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "USERNAME", Description: "Account name (default operator)", Required: false},
	}
}

func (p *Passwd) Run(ctx context.Context, c *console.Console) error {
	username := "operator"
	if len(c.Args) > 0 {
		username = c.Args[0]
	}

	password, err := c.Secret(ctx, "Password for "+username,
		console.Validate(func(answer string) error {
			if len(answer) < 8 {
				return errors.New("password too short (8+ chars)")
			}
			return nil
		}),
	)
	if err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user, err := model.Query[models.User]().WhereEq("username", username).First(ctx)
	if err == nil {
		user.Password = hashed
		if err := model.Save(ctx, &user); err != nil {
			return err
		}
		if _, err := db.Table("sessions").WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}
	} else if errors.Is(err, sql.ErrNoRows) {
		user = models.User{Username: username, Password: hashed}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	} else {
		return err
	}

	c.Successf("password set for %s", username)

	return nil
}
