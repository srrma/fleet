package commands

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"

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

	password, err := readPassword(ctx, c, username)
	if err != nil {
		return err
	}
	if len(password) < 8 {
		c.Error("password too short (8+ chars)")

		return console.Exit(2)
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

// readPassword uses the hidden console prompt on a terminal and falls back
// to one stdin line when piped, which is how fleet-hub was provisioned...
func readPassword(ctx context.Context, c *console.Console, username string) (string, error) {
	if c.Input != nil {
		return c.Secret(ctx, "Password for "+username)
	}

	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}

	return strings.TrimRight(line, "\r\n"), nil
}
