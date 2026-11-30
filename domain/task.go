package domain

import "time"

// DefaultQueue é a fila usada quando o workflow não escolhe outra.
const DefaultQueue = "default"

type TaskKind string

const (
	// TaskKindWorkflow avisa o worker: "este workflow precisa de uma decisão (rodar o código dele)".
	TaskKindWorkflow TaskKind = "workflow_task"
)

type TaskStatus string

const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)

// Task é um aviso de "há trabalho a fazer". Quem consome é o worker (card F1-05).
// Os campos de lease (quem pegou e até quando) entram no F1-05.
type Task struct {
	ID         int64      `json:"id"          gorm:"primaryKey;autoIncrement"`
	WorkflowID int64      `json:"workflow_id" gorm:"not null;index"`
	Queue      string     `json:"queue"       gorm:"type:varchar(100);not null;index:idx_tasks_poll,priority:1"`
	Kind       TaskKind   `json:"kind"        gorm:"type:varchar(30);not null"`
	Status     TaskStatus `json:"status"      gorm:"type:varchar(20);not null;index:idx_tasks_poll,priority:2"`

	// ScheduledAt é a partir de quando a tarefa pode ser pega.
	ScheduledAt time.Time `json:"scheduled_at" gorm:"not null;index:idx_tasks_poll,priority:3"`
	CreatedAt   time.Time `json:"created_at"`
}
