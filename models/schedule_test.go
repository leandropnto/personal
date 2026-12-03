package models_test

import (
	"app/models"
	"testing"
)

func TestAvailabilityPreservesTheOldSchedulingRules(t *testing.T) {
	day := models.ScheduleDay{ID: 5, StartMinute: 540, EndMinute: 1140}
	offering := models.Offering{ID: 10, ScheduleDayID: day.ID, DurationMinutes: 45, Quantity: 4}
	slots := models.AvailableSlots(day, offering, nil)
	if len(slots) != 38 || slots[0].Start != "09:00" || slots[len(slots)-1].End != "19:00" {
		t.Fatalf("unexpected slots: %+v", slots)
	}
	bookings := []models.Booking{{ScheduleDayID: day.ID, OfferingID: 11, StartMinute: 540, EndMinute: 585}}
	slots = models.AvailableSlots(day, offering, bookings)
	if len(slots) == 0 || slots[0].Start != "09:45" {
		t.Fatalf("another service did not block the trainer: %+v", slots)
	}
	for i := range 4 {
		bookings = append(bookings, models.Booking{OfferingID: offering.ID, StartMinute: 585 + i*45, EndMinute: 630 + i*45})
	}
	if slots := models.AvailableSlots(day, offering, bookings); len(slots) != 0 {
		t.Fatal("daily quota was exceeded")
	}

	day.StartMinute, day.EndMinute = 545, 660
	slots = models.AvailableSlots(day, offering, nil)
	if len(slots) < 2 || slots[0].Start != "09:05" || slots[1].Start != "09:20" {
		t.Fatalf("starts must advance from the work start: %+v", slots)
	}
	day.StartMinute, day.EndMinute = 1380, 1440
	slots = models.AvailableSlots(day, offering, nil)
	if slots[len(slots)-1].End != "24:00" {
		t.Fatalf("midnight end was lost: %+v", slots)
	}
}

func TestScheduleChangesPreserveConfirmedSessions(t *testing.T) {
	booking := models.Booking{OfferingID: 7, StartMinute: 540, EndMinute: 585}
	day := models.ScheduleDay{StartMinute: 540, EndMinute: 1140}
	offering := models.Offering{ID: 7, DurationMinutes: 45, Quantity: 2}
	for _, test := range []struct {
		name      string
		day       models.ScheduleDay
		offerings []models.Offering
		bookings  []models.Booking
		allowed   bool
	}{
		{"unchanged", day, []models.Offering{offering}, []models.Booking{booking}, true},
		{"shorten free end", models.ScheduleDay{StartMinute: 540, EndMinute: 600}, []models.Offering{offering}, []models.Booking{booking}, true},
		{"extend on same grid", models.ScheduleDay{StartMinute: 525, EndMinute: 1140}, []models.Offering{offering}, []models.Booking{booking}, true},
		{"remove reserved service", day, nil, []models.Booking{booking}, false},
		{"change reserved duration", day, []models.Offering{{ID: 7, DurationMinutes: 30, Quantity: 2}}, []models.Booking{booking}, false},
		{"move work start", models.ScheduleDay{StartMinute: 555, EndMinute: 1140}, []models.Offering{offering}, []models.Booking{booking}, false},
		{"change start grid", models.ScheduleDay{StartMinute: 535, EndMinute: 1140}, []models.Offering{offering}, []models.Booking{booking}, false},
		{"reduce reserved quota", day, []models.Offering{{ID: 7, DurationMinutes: 45, Quantity: 1}}, []models.Booking{booking, {OfferingID: 7, StartMinute: 585, EndMinute: 630}}, false},
		{"remove unreserved service", day, nil, nil, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if allowed := models.PreservesBookings(test.day, test.offerings, test.bookings); allowed != test.allowed {
				t.Fatalf("allowed = %v, want %v", allowed, test.allowed)
			}
		})
	}
}
