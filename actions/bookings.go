package actions

import (
	"app/models"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type BookingInput struct {
	StudentID string `json:"student_id"`
	ServiceID string `json:"service_id"`
	Start     string `json:"start"`
}

func (f *BookingInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StudentID, rule.Max(255)),
		rule.Field(&f.ServiceID, rule.Required, rule.Max(255)),
		rule.Field(&f.Start, rule.Required, rule.DateFormat("15:04")),
	)
}

func PrepareBooking(r *web.Request, form *BookingInput) (*date.Date, error) {
	user := models.CurrentUser(r)
	if user.Role == models.StudentRole {
		if form.StudentID != "" {
			return nil, invalid("student_id", "A reserva usa o aluno da sua conta")
		}
		form.StudentID = *user.StudentID
	}
	if form.StudentID == "" {
		return nil, invalid("student_id", "Escolha o aluno")
	}
	workDate, err := date.Parse(r.PathValue("date"))
	if err != nil || workDate.Year < 1 {
		return nil, invalid("date", "Data Inválida")
	}

	return &workDate, nil
}
