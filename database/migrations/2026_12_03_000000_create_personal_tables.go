package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPersonalTables(ctx context.Context) error {
	if err := schema.Create(ctx, "trainers", func(t *schema.Blueprint) {
		t.String("id").Primary()
		t.String("name")
		t.String("email").Unique()
		t.String("phone").Nullable()
		t.Timestamps()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "students", func(t *schema.Blueprint) {
		t.String("id").Primary()
		t.String("name")
		t.String("email").Unique()
		t.String("phone")
		t.Enum("sex", "masculino", "feminino")
		t.Date("birth_date")
		t.BigInteger("weight_grams")
		t.BigInteger("height_millimeters")
		t.Text("notes")
		t.Timestamps()
		t.Check("students_measurements_check", "weight_grams > 0 AND height_millimeters > 0")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "users", func(t *schema.Blueprint) {
		t.String("username").Nullable().Unique()
		t.Enum("role", "administrador", "apoio", "treinador", "estudante").Default("estudante")
		t.String("trainer_id").Nullable().Unique()
		t.Foreign("trainer_id").References("trainers")
		t.String("student_id").Nullable().Unique()
		t.Foreign("student_id").References("students")
		t.Check("users_profile_check", "username IS NULL OR (role IN ('administrador', 'apoio') AND trainer_id IS NULL AND student_id IS NULL) OR (role = 'treinador' AND trainer_id IS NOT NULL AND student_id IS NULL) OR (role = 'estudante' AND student_id IS NOT NULL AND trainer_id IS NULL)")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "support_trainers", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.String("trainer_id")
		t.Foreign("trainer_id").References("trainers")
		t.Unique("user_id", "trainer_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "schedule_days", func(t *schema.Blueprint) {
		t.ID()
		t.String("trainer_id")
		t.Foreign("trainer_id").References("trainers")
		t.Date("work_date")
		t.Integer("start_minute")
		t.Integer("end_minute")
		t.Timestamps()
		t.Unique("trainer_id", "work_date")
		t.Check("schedule_days_interval_check", "start_minute >= 0 AND start_minute < end_minute AND end_minute <= 1440")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "offerings", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("schedule_day_id").Constrained().CascadeOnDelete()
		t.String("service_id")
		t.Integer("duration_minutes")
		t.Integer("quantity")
		t.Unique("schedule_day_id", "service_id")
		t.Unique("id", "schedule_day_id")
		t.Check("offerings_positive_check", "duration_minutes > 0 AND duration_minutes <= 1440 AND quantity > 0")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "bookings", func(t *schema.Blueprint) {
		t.String("id").Primary()
		t.ForeignID("schedule_day_id").Constrained()
		t.ForeignID("offering_id")
		t.Foreign("offering_id", "schedule_day_id").References("offerings", "id", "schedule_day_id")
		t.String("student_id").Index()
		t.Foreign("student_id").References("students")
		t.Integer("start_minute")
		t.Integer("end_minute")
		t.Timestamps()
		t.Unique("schedule_day_id", "start_minute")
		t.Check("bookings_interval_check", "start_minute >= 0 AND start_minute < end_minute AND end_minute <= 1440")
	})
}
