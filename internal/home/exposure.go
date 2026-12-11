package home

import (
	"encoding/json/v2"
	"errors"
)

// Read the explicit Assist permission from the HA registry response.
// Missing permission, malformed data and mismatched entities fail closed.
func conversationExposure(raw []byte, id string) (bool, error) {
	var value struct {
		EntityID  string `json:"entity_id"`
		ExposedTo struct {
			Conversation *bool `json:"conversation"`
		} `json:"exposed_to"`
		EntityEntry *struct {
			ID      string `json:"entity_id"`
			Options struct {
				Conversation struct {
					ShouldExpose *bool `json:"should_expose"`
				} `json:"conversation"`
			} `json:"options"`
		} `json:"entity_entry"`
	}
	if json.Unmarshal(raw, &value) != nil {
		return false, errors.New("invalid home exposure")
	}
	if value.EntityID != id {
		return false, errors.New("home exposure entity mismatch")
	}
	if value.EntityEntry == nil {
		return value.ExposedTo.Conversation != nil && *value.ExposedTo.Conversation, nil
	}
	if value.EntityEntry.ID != id {
		return false, errors.New("home exposure entity mismatch")
	}
	permission := value.EntityEntry.Options.Conversation.ShouldExpose
	return permission != nil && *permission, nil
}
