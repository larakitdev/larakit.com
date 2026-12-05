package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CreateUser creates a person who may sign in to the admin panel. It asks for
// what the options leave out, so it also works without a terminal, such as in
// a container: user:create --name=… --email=… --password=….
type CreateUser struct {
	name, email, password string
}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a member of the team, who may open the admin panel" }

func (u *CreateUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.name, "name", "", "The user's name")
	flags.StringVar(&u.email, "email", "", "The user's email address")
	flags.StringVar(&u.password, "password", "", "The user's password")
}

func (u *CreateUser) Run(ctx context.Context, c *console.Console) error {
	var err error
	if u.name == "" {
		if u.name, err = c.Ask(ctx, "Name", console.Required()); err != nil {
			return err
		}
	}
	if u.email == "" {
		if u.email, err = c.Ask(ctx, "Email address", console.Required()); err != nil {
			return err
		}
	}
	if u.password == "" {
		if u.password, err = c.Secret(ctx, "Password", console.Required()); err != nil {
			return err
		}
	}
	hashed, err := hash.Make(ctx, u.password)
	if err != nil {
		return err
	}
	if err := model.Create(ctx, &models.User{Name: u.name, Email: u.email, Password: &hashed, IsAdmin: true}); err != nil {
		return err
	}
	c.Success("User created. They can sign in at /login.")
	return nil
}
