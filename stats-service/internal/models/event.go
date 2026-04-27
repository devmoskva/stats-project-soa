package models

import (
	"encoding/json"
	"errors"
	"time"
)


type EntityType string

const (
	EntityPost  EntityType = "post"
	EntityPromo EntityType = "promo"
)


type Action string

const (
	ActionView    Action = "view"
	ActionLike    Action = "like"
	ActionComment Action = "comment"
	ActionClick   Action = "click"
)




type Event struct {
	EntityType EntityType `json:"entity_type"`
	EntityID   string     `json:"entity_id"`
	UserID     string     `json:"user_id"`
	Action     Action     `json:"action"`
	Timestamp  time.Time  `json:"timestamp"`
}



func (e Event) Validate() error {
	if e.EntityID == "" {
		return errors.New("entity_id is required")
	}
	if e.UserID == "" {
		return errors.New("user_id is required")
	}
	switch e.EntityType {
	case EntityPost:
		switch e.Action {
		case ActionView, ActionLike, ActionComment:
		default:
			return errors.New("invalid action for post: " + string(e.Action))
		}
	case EntityPromo:
		switch e.Action {
		case ActionView, ActionClick, ActionComment:
		default:
			return errors.New("invalid action for promo: " + string(e.Action))
		}
	default:
		return errors.New("unknown entity_type: " + string(e.EntityType))
	}
	if e.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}


func ParseEvent(raw []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(raw, &e); err != nil {
		return Event{}, err
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}
	if err := e.Validate(); err != nil {
		return Event{}, err
	}
	return e, nil
}
