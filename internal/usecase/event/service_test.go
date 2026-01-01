package event_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/mtk14m/goticket/internal/domain/event"
	usecase "github.com/mtk14m/goticket/internal/usecase/event"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockEventRepo comme fausse base de donnée qui utilise "testify/mock"
type MockEventRepo struct {
	mock.Mock
}

// Implementation de l'interface Repository pour les test ### faire attention d'avoir les même méthodes
func (m *MockEventRepo) Save(ctx context.Context, e *domain.Event) error {
	//On dit au mock: "j'ai été appelé avec les arguments"
	args := m.Called(ctx, e)
	//On return ce que le test nous a dit retourner ici (nil ou erreur)
	return args.Error(0)
}

func (m *MockEventRepo) FindById(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	args := m.Called(ctx, id)
	//On gère le nil typé
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Event), args.Error(1)
}

func (m *MockEventRepo) List(ctx context.Context) ([]*domain.Event, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*domain.Event), args.Error(1)
}

// On peut maintenant tester notre service
func TestCreateEvent_Sucess(t *testing.T) {
	//1. Setup
	mockRepo := new(MockEventRepo)
	service := usecase.NewService(mockRepo)

	dto := usecase.CreateEventDTO{
		Title:    "Test Event",
		Location: "Paris",
		Capacity: 100,
		Date:     time.Now().Add(24 * time.Hour),
	}

	//On definie nos attentes, quan Create est appelé peu import de le context, le retour doit être nil
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*event.Event")).Return(nil)

	//Exécution
	createdEvent, err := service.CreateEvent(context.Background(), &dto)

	//Assertions
	assert.NoError(t, err)
	assert.NotNil(t, createdEvent)
	assert.Equal(t, dto.Title, createdEvent.Title)

	//On vérifie que le mocks est bien appelé
	mockRepo.AssertExpectations(t)
}
