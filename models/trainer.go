package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Trainer struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     *string   `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SupportTrainer struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	TrainerID string `json:"trainer_id"`
}

func ManageTrainer(ctx context.Context, trainerID string) auth.Ability[User] {
	return func(user *User) error {
		if user.Role == Administrator || user.Role == TrainerRole && user.TrainerID != nil && *user.TrainerID == trainerID {
			return nil
		}
		if user.Role == Support {
			exists, err := model.Query[SupportTrainer]().WhereEq("user_id", user.ID).WhereEq("trainer_id", trainerID).Exists(ctx)
			if err != nil {
				return err
			}
			if exists {
				return nil
			}
		}
		return auth.DenyAsNotFound()
	}
}

func ViewTrainer(ctx context.Context, trainerID string) auth.Ability[User] {
	return func(user *User) error {
		if user.Role == StudentRole {
			return nil
		}
		return ManageTrainer(ctx, trainerID)(user)
	}
}

func VisibleTrainers(ctx context.Context, user *User) ([]Trainer, error) {
	query := model.Query[Trainer]().OrderBy("name").OrderBy("id")
	switch user.Role {
	case Administrator, StudentRole:
	case TrainerRole:
		if user.TrainerID == nil {
			return []Trainer{}, nil
		}
		query = query.WhereEq("id", *user.TrainerID)
	case Support:
		links, err := model.Query[SupportTrainer]().WhereEq("user_id", user.ID).Get(ctx)
		if err != nil {
			return nil, err
		}
		ids := make([]string, 0, len(links))
		for _, link := range links {
			ids = append(ids, link.TrainerID)
		}
		if len(ids) == 0 {
			return []Trainer{}, nil
		}
		query = query.WhereIn("id", ids)
	default:
		return []Trainer{}, nil
	}
	return query.Get(ctx)
}
