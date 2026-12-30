package commands

import (
	"app/models"
	"context"
	"errors"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
)

type CreateUser struct{}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Describe the command" }

func (cmd *CreateUser) Run(ctx context.Context, out *console.Console) error {
	name, err := out.Ask(ctx, "Name")
	if err != nil {
		return err
	}

	email, err := out.Ask(ctx, "Email")
	if err != nil {
		return err
	}

	password, err := out.Secret(ctx, "Password")
	if err != nil {
		return err
	}

	confirm, err := out.Secret(ctx, "Confirm Password")
	if err != nil {
		return err
	}

	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if name == "" || email == "" || password == "" {
		return errors.New("name, email, and password cannot be empty")
	}

	if password != confirm {
		return errors.New("passwords do not match")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user := models.User{
		Name:     name,
		Email:    email,
		Password: hashed,
	}

	if err := model.Create(ctx, &user); err != nil {
		return err
	}
	out.Success("Created user " + user.Email + " with ID " + user.ID.String())

	return nil
}
