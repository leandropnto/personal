package factories

import (
	"app/models"
	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/factory"
)

var Trainer = factory.New(func(fake *factory.Faker) models.Trainer {
	return models.Trainer{ID: uuid.NewString(), Name: fake.Name(), Email: fake.Unique().Email()}
})

var Student = factory.New(func(fake *factory.Faker) models.Student {
	birth, _ := date.Parse("2000-01-01")
	return models.Student{ID: uuid.NewString(), Name: fake.Name(), Email: fake.Unique().Email(), Phone: "11999999999", Sex: "feminino", BirthDate: birth, WeightGrams: 65000, HeightMillimeters: 1700, Notes: "Cadastro inicial"}
})

var ScheduleDay = factory.New(func(fake *factory.Faker) models.ScheduleDay {
	day, _ := date.Parse("2099-01-01")
	return models.ScheduleDay{WorkDate: day, StartMinute: 540, EndMinute: 1140}
})

var Offering = factory.New(func(fake *factory.Faker) models.Offering {
	return models.Offering{ServiceID: "musculacao", DurationMinutes: 45, Quantity: 4}
})

var Booking = factory.New(func(fake *factory.Faker) models.Booking {
	return models.Booking{ID: uuid.NewString(), StartMinute: 540, EndMinute: 585}
})

var SupportTrainer = factory.New(func(fake *factory.Faker) models.SupportTrainer { return models.SupportTrainer{} })
