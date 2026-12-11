package home

import (
	"context"
	"encoding/json/jsontext"
	"testing"
)

func TestConversationExposureCompatibility(t *testing.T) {
	cases := []struct {
		name, raw       string
		want, wantError bool
	}{
		{"unregistered permitted", `{"entity_id":"light.test","entity_entry":null,"exposed_to":{"conversation":true}}`, true, false},
		{"unregistered denied", `{"entity_id":"light.test","entity_entry":null,"exposed_to":{"conversation":false}}`, false, false},
		{"registered permitted", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{"conversation":{"should_expose":true}}}}`, true, false},
		{"registered denied", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{"conversation":{"should_expose":false}}}}`, false, false},
		{"registered missing permission", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{}}}`, false, false},
		{"registered null permission", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{"conversation":{"should_expose":null}}}}`, false, false},
		{"missing nested entity id", `{"entity_id":"light.test","entity_entry":{"options":{"conversation":{"should_expose":true}}}}`, false, true},
		{"registered denial takes precedence", `{"entity_id":"light.test","exposed_to":{"conversation":true},"entity_entry":{"entity_id":"light.test","options":{"conversation":{"should_expose":false}}}}`, false, false},
		{"wrong unregistered entity", `{"entity_id":"light.other","entity_entry":null,"exposed_to":{"conversation":true}}`, false, true},
		{"mismatched registry entity", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.other","options":{"conversation":{"should_expose":true}}}}`, false, true},
		{"malformed", `{`, false, true},
		{"wrong permission type", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{"conversation":{"should_expose":"true"}}}}`, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := conversationExposure([]byte(tc.raw), "light.test")
			if got != tc.want || (err != nil) != tc.wantError {
				t.Fatalf("got %v error %v; want %v error %v", got, err, tc.want, tc.wantError)
			}
		})
	}
}

func TestExposureCompatibilityThroughController(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		want      bool
		wantError bool
	}{
		{"unregistered", `{"entity_id":"light.test","entity_entry":null,"exposed_to":{"conversation":true}}`, true, false},
		{"registry entry", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{"conversation":{"should_expose":true}}}}`, true, false},
		{"registry denied", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{"conversation":{"should_expose":false}}}}`, false, false},
		{"registry unspecified", `{"entity_id":"light.test","entity_entry":{"entity_id":"light.test","options":{}}}`, false, false},
		{"wrong entity", `{"entity_id":"light.other","entity_entry":null,"exposed_to":{"conversation":true}}`, false, true},
		{"invalid response", `{`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := Controller{Tools: toolFunc(func(_ context.Context, name string, args map[string]any) (jsontext.Value, error) {
				calls++
				if name != "ha_get_entity" || args["entity_id"] != "light.test" {
					t.Fatalf("unexpected tool call: %s %v", name, args)
				}
				return jsontext.Value(tc.raw), nil
			})}
			for range 2 {
				got, err := c.exposed(t.Context(), "light.test", true)
				if got != tc.want || (err != nil) != tc.wantError {
					t.Fatalf("got %v, error %v; want %v, error %v", got, err, tc.want, tc.wantError)
				}
			}
			wantCalls := 1
			if tc.wantError {
				wantCalls = 2 // Invalid responses must not become cached permission decisions.
			}
			if calls != wantCalls {
				t.Fatalf("tool called %d times, want %d", calls, wantCalls)
			}
		})
	}
}
