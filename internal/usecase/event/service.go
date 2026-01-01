package event

import (
	"context"
	"time"

	domain "github.com/mtk14m/goticket/internal/domain/event"

	"github.com/google/uuid"
)

// On crée un DTO pour séparer ce que l'utilisateur envoi et notre objet interne
type CreateEventDTO struct {
	Title       string
	Description string
	Location    string
	Capacity    int
	Date        time.Time
}

// Service pour gerer la logique applicative
type Service struct {
	repo domain.Repository
}

// On crée une nouvelle instance pour service et on fait l'injection de dépendance, indépendament de la base de donnée
func NewService(repo domain.Repository) *Service {
	return &Service{
		repo: repo,
	}
}

// CreateEvent qui permet de creer l'event (l'orchestrateur)
func (s *Service) CreateEvent(ctx context.Context, dto *CreateEventDTO) (*domain.Event, error) {
	//on crée d'abord l'objet event
	e, err := domain.NewEvent(
		dto.Title,
		dto.Description,
		dto.Location,
		dto.Capacity,
		dto.Date,
	)
	//on check erreur
	if err != nil {
		return nil, err
	}

	//on save l'objet event
	if err := s.repo.Save(ctx, e); err != nil {
		return nil, err
	}

	//si tout est bon on return event et erreur
	return e, nil
}

// Trouver une event
func (s *Service) GetEvent(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	return s.repo.FindById(ctx, id)
}

func (s *Service) GetAll(ctx context.Context) ([]*domain.Event, error) {
	return s.repo.List(ctx)
}
