package actions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func CreateTrainer(ctx context.Context, trainer models.Trainer, photo *web.Upload) (models.Trainer, error) {
	path, err := storeTrainerPhoto(ctx, photo)
	if err != nil {
		return models.Trainer{}, err
	}
	trainer.PhotoPath = path
	created, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Trainer, error) {
		if err := model.Create(ctx, &trainer); err != nil {
			return models.Trainer{}, err
		}
		return trainer, nil
	})
	if err != nil {
		cleanupTrainerPhoto(ctx, path)
		return models.Trainer{}, fmt.Errorf("create trainer: %w", err)
	}
	return created, nil
}

func UpdateTrainer(ctx context.Context, changes models.Trainer, photo *web.Upload, removePhoto bool) (models.Trainer, error) {
	if photo != nil && removePhoto {
		return models.Trainer{}, invalid("photo", "Escolha uma nova foto ou remova a atual, uma opção por vez.")
	}
	path, err := storeTrainerPhoto(ctx, photo)
	if err != nil {
		return models.Trainer{}, err
	}
	trainer, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Trainer, error) {
		trainer, err := model.Query[models.Trainer]().LockForUpdate().Find(ctx, changes.ID)
		if err != nil {
			return models.Trainer{}, err
		}
		previous := trainer.PhotoPath
		trainer.Name, trainer.Email, trainer.Phone = changes.Name, changes.Email, changes.Phone
		if photo != nil {
			trainer.PhotoPath = path
		} else if removePhoto {
			trainer.PhotoPath = nil
		}
		if err := model.Save(ctx, &trainer); err != nil {
			return models.Trainer{}, err
		}
		if previous != nil && (photo != nil || removePhoto) {
			if err := db.AfterCommit(ctx, func(ctx context.Context) error {
				return storage.Use("public").Delete(ctx, *previous)
			}); err != nil {
				return models.Trainer{}, err
			}
		}
		return trainer, nil
	})
	if err != nil {
		cleanupTrainerPhoto(ctx, path)
		return models.Trainer{}, fmt.Errorf("update trainer: %w", err)
	}
	return trainer, nil
}

func storeTrainerPhoto(ctx context.Context, photo *web.Upload) (*string, error) {
	if photo == nil {
		return nil, nil
	}
	path, err := photo.Store(ctx, storage.Use("public"), "trainers/photos")
	if err != nil {
		return nil, fmt.Errorf("store trainer photo: %w", err)
	}
	return &path, nil
}

func cleanupTrainerPhoto(ctx context.Context, path *string) {
	if path == nil {
		return
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := storage.Use("public").Delete(cleanup, *path); err != nil {
		slog.ErrorContext(ctx, "Failed to clean up an uncommitted trainer photo", "error", err)
	}
}
