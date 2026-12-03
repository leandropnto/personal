package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type AccountInput struct {
	Name       string   `json:"name"`
	Email      string   `json:"email" transform:"lowercase"`
	Username   string   `json:"username" transform:"lowercase"`
	Password   string   `json:"password"`
	Role       string   `json:"role"`
	TrainerID  *string  `json:"trainer_id"`
	StudentID  *string  `json:"student_id"`
	TrainerIDs []string `json:"trainer_ids"`
}

func (f *AccountInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Username, rule.Required, rule.Max(128), rule.Regex(`^[a-z0-9][a-z0-9._@+\-]*$`), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(15), hash.Password),
		rule.Field(&f.Role, rule.Required, rule.In(models.Administrator, models.Support, models.TrainerRole, models.StudentRole)),
		rule.Field(&f.TrainerID, model.Exists[models.Trainer]()),
		rule.Field(&f.StudentID, model.Exists[models.Student]()),
		rule.Field(&f.TrainerIDs, rule.Max(100), rule.Each(rule.Required, rule.Distinct, model.Exists[models.Trainer]())),
	)
}

func CreateAccount(ctx context.Context, input AccountInput) (models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		user := models.User{}
		linkedTrainer := input.TrainerID != nil && *input.TrainerID != ""
		linkedStudent := input.StudentID != nil && *input.StudentID != ""
		valid := false
		switch input.Role {
		case models.Administrator:
			valid = !linkedTrainer && !linkedStudent && len(input.TrainerIDs) == 0
		case models.Support:
			valid = !linkedTrainer && !linkedStudent && len(input.TrainerIDs) > 0
		case models.TrainerRole:
			valid = linkedTrainer && !linkedStudent && len(input.TrainerIDs) == 0
		case models.StudentRole:
			valid = linkedStudent && !linkedTrainer && len(input.TrainerIDs) == 0
		}
		if !valid {
			return user, invalid("role", "Confira os vínculos exigidos para o perfil selecionado.")
		}
		password, err := hash.Make(ctx, input.Password)
		if err != nil {
			return user, err
		}
		username := strings.ToLower(strings.TrimSpace(input.Username))
		user = models.User{Name: input.Name, Email: input.Email, Username: &username, Password: password, Role: input.Role, TrainerID: input.TrainerID, StudentID: input.StudentID}
		if err := model.Create(ctx, &user); err != nil {
			if db.IsUniqueViolation(err) {
				return user, conflict("username", "Usuário, e-mail ou perfil já vinculado a outra conta.")
			}
			return user, err
		}
		if err := ReplaceSupportLinks(ctx, &user, input.TrainerIDs); err != nil {
			return user, err
		}
		return user, nil
	})
}

func ReplaceSupportLinks(ctx context.Context, user *models.User, trainerIDs []string) error {
	if user.Role != models.Support && len(trainerIDs) > 0 {
		return invalid("trainer_ids", "Somente contas de apoio possuem vínculos com vários treinadores.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID); err != nil {
			return err
		}
		if _, err := db.Table("support_trainers").WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}
		for _, trainerID := range trainerIDs {
			link := models.SupportTrainer{UserID: user.ID, TrainerID: trainerID}
			if err := model.Create(ctx, &link); err != nil {
				return err
			}
		}
		return nil
	})
}
