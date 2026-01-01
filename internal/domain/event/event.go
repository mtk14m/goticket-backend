package event

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Erreurs métiers
var (
	ErrInvalidEventData = errors.New("invalid event data")
	ErrEventDateInPast  = errors.New("Event date cannot be in the past")
	ErrEventCapacity    = errors.New("Event capacity must be greater than zero")
)

// Struct event
type Event struct {
	ID          uuid.UUID
	Title       string
	Description string
	Location    string
	Capacity    int
	Date        time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Methode factory NewEvent
func NewEvent(title, description, location string, capacity int, date time.Time) (*Event, error) {

	if title == "" || location == "" {
		return nil, ErrInvalidEventData

	}
	if capacity <= 0 {
		return nil, ErrEventCapacity
	}
	if date.Before(time.Now()) {
		return nil, ErrEventDateInPast
	}

	return &Event{
		ID:          uuid.New(),
		Title:       title,
		Description: description,
		Location:    location,
		Capacity:    capacity,
		Date:        date,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}, nil
}
