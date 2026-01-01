package event

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Erreurs Métiers
var (
	ErrEventNotFound = errors.New("Event not found")
)

type Repository interface {
	//Save event
	Save(ctx context.Context, e *Event) error

	//get event byId
	FindById(ctx context.Context, id uuid.UUID) (*Event, error)

	//List all event
	List(ctx context.Context) ([]*Event, error)
}
