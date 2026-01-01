package event_test

import (
	"testing"
	"time"

	"github.com/mtk14m/goticket/internal/domain/event"
	"github.com/stretchr/testify/assert"
)

func TestNewEvent(t *testing.T) {
	//Table test driven
	tests := []struct {
		name        string
		title       string
		description string
		location    string
		capacity    int
		date        time.Time
		expectedErr error
	}{
		{
			name:        "Valid Event",
			title:       "Concert Go",
			location:    "Paris",
			capacity:    100,
			date:        time.Now().Add(24 * time.Hour), // Demain
			expectedErr: nil,
		},
		{
			name:        "Empty Title",
			title:       "",
			location:    "Paris",
			capacity:    100,
			date:        time.Now().Add(24 * time.Hour),
			expectedErr: event.ErrInvalidEventData,
		},
		{
			name:        "Past Date",
			title:       "Concert Passé",
			location:    "Lyon",
			capacity:    50,
			date:        time.Now().Add(-24 * time.Hour), // Hier
			expectedErr: event.ErrEventDateInPast,
		},
		{
			name:        "Zero Capacity",
			title:       "Conférence Zero",
			location:    "Marseille",
			capacity:    0,
			date:        time.Now().Add(24 * time.Hour),
			expectedErr: event.ErrEventCapacity,
		},
	}

	for _, tt := range tests {
		//On crée des sous-tests
		t.Run(tt.name, func(t *testing.T) {
			e, err := event.NewEvent(tt.title, "desc", tt.location, tt.capacity, tt.date)

			if tt.expectedErr != nil {
				//On verifie que l'erreur retournée est bien celle attendue
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, e)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, e)
				assert.Equal(t, tt.title, e.Title)
				//On vérifie que l'id est bien generer
				assert.NotEmpty(t, e.ID)
			}
		})
	}
}
