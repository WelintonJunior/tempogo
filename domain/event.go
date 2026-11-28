package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

type Type string

const (
	WorkflowStarted   Type = "WorkflowStarted"
	ActivityScheduled Type = "ActivityScheduled"
	ActivityCompleted Type = "ActivityCompleted"
	ActivityFailed    Type = "ActivityFailed"
	TimerStarted      Type = "TimerStarted"
	TimerFired        Type = "TimerFired"
	SignalReceived    Type = "SignalReceived"
	WorkflowCompleted Type = "WorkflowCompleted"
	WorkflowFailed    Type = "WorkflowFailed"
)

// Event é imutável: depois de criado, nunca é alterado.
type Event struct {
	WorkflowID int64           `json:"workflow_id" gorm:"primaryKey;autoIncrement:false"`
	ID         int64           `json:"id"          gorm:"primaryKey;autoIncrement:false"`
	Type       Type            `json:"type"        gorm:"type:varchar(50);not null"`
	Timestamp  time.Time       `json:"timestamp"   gorm:"not null"`
	Payload    json.RawMessage `json:"payload"     gorm:"type:jsonb;not null"`
}

func (Event) TableName() string { return "events" }

// New cria um evento serializando o payload para JSON.
func NewEvent(id, workflowID int64, t Type, payload any) (Event, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("serializar payload de %s: %w", t, err)
	}
	return Event{
		ID:         id,
		WorkflowID: workflowID,
		Type:       t,
		Timestamp:  time.Now().UTC(),
		Payload:    raw,
	}, nil
}

// Decode lê o payload para a struct informada.
func (e Event) Decode(into any) error {
	return json.Unmarshal(e.Payload, into)
}
