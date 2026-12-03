package models

import (
	"fmt"
	"time"

	"go.laravel.com/date"
)

type ScheduleDay struct {
	ID          int64     `json:"id"`
	TrainerID   string    `json:"trainer_id"`
	WorkDate    date.Date `json:"work_date"`
	StartMinute int       `json:"start_minute"`
	EndMinute   int       `json:"end_minute"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Offering struct {
	ID              int64  `json:"id"`
	ScheduleDayID   int64  `json:"schedule_day_id"`
	ServiceID       string `json:"service_id"`
	DurationMinutes int    `json:"duration_minutes"`
	Quantity        int    `json:"quantity"`
}

type Booking struct {
	ID            string    `json:"id"`
	ScheduleDayID int64     `json:"schedule_day_id"`
	OfferingID    int64     `json:"offering_id"`
	StudentID     string    `json:"student_id"`
	StartMinute   int       `json:"start_minute"`
	EndMinute     int       `json:"end_minute"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Slot struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

func AvailableSlots(day ScheduleDay, offering Offering, bookings []Booking) []Slot {
	slots := []Slot{}
	used := 0
	for _, booking := range bookings {
		if booking.OfferingID == offering.ID {
			used++
		}
	}
	if used >= offering.Quantity {
		return slots
	}
	for start := day.StartMinute; start+offering.DurationMinutes <= day.EndMinute; start += 15 {
		end := start + offering.DurationMinutes
		conflict := false
		for _, booking := range bookings {
			if start < booking.EndMinute && booking.StartMinute < end {
				conflict = true
				break
			}
		}
		if !conflict {
			slots = append(slots, Slot{Start: Clock(start), End: Clock(end)})
		}
	}
	return slots
}

func PreservesBookings(day ScheduleDay, offerings []Offering, bookings []Booking) bool {
	byID := make(map[int64]Offering, len(offerings))
	for _, offering := range offerings {
		byID[offering.ID] = offering
	}
	used := map[int64]int{}
	for _, booking := range bookings {
		offering, exists := byID[booking.OfferingID]
		used[booking.OfferingID]++
		if !exists || booking.StartMinute < day.StartMinute || booking.EndMinute > day.EndMinute ||
			(booking.StartMinute-day.StartMinute)%15 != 0 || offering.DurationMinutes != booking.EndMinute-booking.StartMinute ||
			used[booking.OfferingID] > offering.Quantity {
			return false
		}
	}
	return true
}

func Clock(minute int) string { return fmt.Sprintf("%02d:%02d", minute/60, minute%60) }

func ParseClock(value string) (int, error) {
	if value == "24:00" {
		return 1440, nil
	}
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return 0, err
	}
	return parsed.Hour()*60 + parsed.Minute(), nil
}
