package commands

import (
	"context"
	"flag"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/validation"

	"app/actions"
	"app/models"
)

type CreateAdmin struct{ username, email, name string }

func (*CreateAdmin) Name() string        { return "app:admin" }
func (*CreateAdmin) Description() string { return "Criar uma conta de administrador do My Personal" }
func (c *CreateAdmin) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.username, "username", "", "Nome de usuário")
	flags.StringVar(&c.email, "email", "", "E-mail")
	flags.StringVar(&c.name, "name", "", "Nome completo")
}

func (c *CreateAdmin) Run(ctx context.Context, out *console.Console) error {
	var err error
	if c.username == "" {
		c.username, err = out.Ask(ctx, "Nome de usuário", console.Required())
		if err != nil {
			return err
		}
	}
	if c.email == "" {
		c.email, err = out.Ask(ctx, "E-mail", console.Required())
		if err != nil {
			return err
		}
	}
	if c.name == "" {
		c.name, err = out.Ask(ctx, "Nome completo", console.Required())
		if err != nil {
			return err
		}
	}
	password, err := out.Secret(ctx, "Senha (mínimo de 15 caracteres)", console.Required())
	if err != nil {
		return err
	}
	input := actions.AccountInput{Name: strings.TrimSpace(c.name), Email: strings.ToLower(strings.TrimSpace(c.email)), Username: strings.ToLower(strings.TrimSpace(c.username)), Password: password, Role: models.Administrator}
	failed, err := validation.Validate(ctx, &input)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		for field, messages := range failed.All() {
			out.Errorf("%s: %s", field, strings.Join(messages, " "))
		}
		return console.Exit(1)
	}
	if _, err := actions.CreateAccount(ctx, input); err != nil {
		return err
	}
	out.Success("Administrador criado. Acesse /login para entrar.")
	return nil
}
