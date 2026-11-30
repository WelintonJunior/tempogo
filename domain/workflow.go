package domain

import "time"

type WorkflowStatus string

const (
	WorkflowStatusRunning   WorkflowStatus = "running"
	WorkflowStatusCompleted WorkflowStatus = "completed"
	WorkflowStatusFailed    WorkflowStatus = "failed"
	WorkflowStatusCancelled WorkflowStatus = "cancelled"
)

// Workflow é o "cabeçalho" de uma execução: quem ela é e em que situação está.
// O que aconteceu com ela fica nos Events (o diário imutável).
type Workflow struct {
	ID int64 `json:"id" gorm:"primaryKey;autoIncrement"`

	// Type é o nome do workflow que o usuário escreveu, ex.: "PedidoWorkflow".
	Type string `json:"type" gorm:"column:workflow_type;type:varchar(100);not null"`

	// Key é a chave de negócio opcional (ex.: "pedido-123").
	// Ponteiro porque "sem chave" precisa ser NULL no banco, e não texto vazio.
	// Só pode existir UM workflow em execução por chave (índice único parcial, criado no migrate).
	Key *string `json:"key,omitempty" gorm:"column:workflow_key;type:varchar(200)"`

	Status WorkflowStatus `json:"status" gorm:"type:varchar(20);not null"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Events []Event `json:"events,omitempty" gorm:"foreignKey:WorkflowID;references:ID"`
}
