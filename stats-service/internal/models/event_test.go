package models_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/example/stats-project/stats-service/internal/models"
)

func TestParseEvent_Valid(t *testing.T) {
	raw := []byte(`{
		"entity_type": "post",
		"entity_id": "p-42",
		"user_id": "u-1",
		"action": "like",
		"timestamp": "2026-04-01T12:00:00Z"
	}`)
	e, err := models.ParseEvent(raw)
	require.NoError(t, err)

	assert.Equal(t, models.EntityPost, e.EntityType)
	assert.Equal(t, "p-42", e.EntityID)
	assert.Equal(t, "u-1", e.UserID)
	assert.Equal(t, models.ActionLike, e.Action)
	assert.Equal(t, 2026, e.Timestamp.Year())
}

func TestParseEvent_MissingTimestampFilled(t *testing.T) {
	raw := []byte(`{"entity_type":"promo","entity_id":"pr-1","user_id":"u-9","action":"click"}`)
	before := time.Now().UTC().Add(-time.Second)
	e, err := models.ParseEvent(raw)
	require.NoError(t, err)

	
	assert.True(t, e.Timestamp.After(before), "timestamp should be filled with now")
}

func TestParseEvent_InvalidJSON(t *testing.T) {
	_, err := models.ParseEvent([]byte(`{not json`))
	assert.Error(t, err)
}

func TestEvent_Validate_Errors(t *testing.T) {
	tests := []struct {
		name  string
		event models.Event
	}{
		{
			name: "empty entity_id",
			event: models.Event{
				EntityType: models.EntityPost, UserID: "u", Action: models.ActionLike,
				Timestamp: time.Now(),
			},
		},
		{
			name: "empty user_id",
			event: models.Event{
				EntityType: models.EntityPost, EntityID: "p", Action: models.ActionLike,
				Timestamp: time.Now(),
			},
		},
		{
			name: "post with click is invalid",
			event: models.Event{
				EntityType: models.EntityPost, EntityID: "p", UserID: "u",
				Action: models.ActionClick, Timestamp: time.Now(),
			},
		},
		{
			name: "promo with like is invalid",
			event: models.Event{
				EntityType: models.EntityPromo, EntityID: "pr", UserID: "u",
				Action: models.ActionLike, Timestamp: time.Now(),
			},
		},
		{
			name: "unknown entity type",
			event: models.Event{
				EntityType: "story", EntityID: "s", UserID: "u",
				Action: models.ActionView, Timestamp: time.Now(),
			},
		},
		{
			name: "zero timestamp",
			event: models.Event{
				EntityType: models.EntityPost, EntityID: "p", UserID: "u",
				Action: models.ActionView,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Error(t, tc.event.Validate())
		})
	}
}

func TestEvent_Validate_Success(t *testing.T) {
	tests := []models.Event{
		{
			EntityType: models.EntityPost, EntityID: "p1", UserID: "u1",
			Action: models.ActionView, Timestamp: time.Now(),
		},
		{
			EntityType: models.EntityPost, EntityID: "p1", UserID: "u1",
			Action: models.ActionLike, Timestamp: time.Now(),
		},
		{
			EntityType: models.EntityPost, EntityID: "p1", UserID: "u1",
			Action: models.ActionComment, Timestamp: time.Now(),
		},
		{
			EntityType: models.EntityPromo, EntityID: "pr1", UserID: "u1",
			Action: models.ActionView, Timestamp: time.Now(),
		},
		{
			EntityType: models.EntityPromo, EntityID: "pr1", UserID: "u1",
			Action: models.ActionClick, Timestamp: time.Now(),
		},
		{
			EntityType: models.EntityPromo, EntityID: "pr1", UserID: "u1",
			Action: models.ActionComment, Timestamp: time.Now(),
		},
	}
	for i, e := range tests {
		t.Run(string(e.EntityType)+"-"+string(e.Action), func(t *testing.T) {
			assert.NoErrorf(t, e.Validate(), "case %d", i)
		})
	}
}
