package domain

import (
	"encoding/json"
	"time"
)

type WorkflowStartedPayload struct {
	WorkflowType string          `json:"workflow_type"`
	WorkflowKey  string          `json:"workflow_key"`
	Input        json.RawMessage `json:"input"`
}

type ActivityScheduledPayload struct {
	ActivityID   string          `json:"activity_id"`
	ActivityType string          `json:"activity_type"`
	Input        json.RawMessage `json:"input"`
}

type ActivityCompletedPayload struct {
	ActivityID string          `json:"activity_id"`
	Result     json.RawMessage `json:"result"`
}

type ActivityFailedPayload struct {
	ActivityID string `json:"activity_id"`
	Error      string `json:"error"`
	Attempt    int    `json:"attempt"`
}

type TimerStartedPayload struct {
	TimerID string    `json:"timer_id"`
	FireAt  time.Time `json:"fire_at"`
}

type TimerFiredPayload struct {
	TimerID string `json:"timer_id"`
}

type SignalReceivedPayload struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

type WorkflowCompletedPayload struct {
	Result json.RawMessage `json:"result"`
}

type WorkflowFailedPayload struct {
	Error string `json:"error"`
}
