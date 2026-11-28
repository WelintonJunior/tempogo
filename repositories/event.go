package repositories

import (
	"context"
	"errors"

	"github.com/WelintonJunior/tempogo/domain"
	"gorm.io/gorm"
)

var (
	ErrConcurrentWrite = errors.New("conflito: o workflow foi alterado por outro escritor")
	ErrInvalidSequence = errors.New("sequência de eventos inválida")
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Append(
	ctx context.Context,
	workflowID int64,
	expectedLastID int64,
	events []domain.Event,
) error {
	if len(events) == 0 {
		return nil
	}

	// models := make([]domain.Event, len(events))
	// for i, ev := range events {
	// 	want := expectedLastID + int64(i) + 1
	// 	if ev.WorkflowID != workflowID || ev.ID != want {
	// 		return fmt.Errorf("%w: evento na posição %d deveria ter ID %d", ErrInvalidSequence, i, want)
	// 	}
	// 	models[i] = domain.Event{
	// 		WorkflowID: ev.WorkflowID,
	// 		ID:         ev.ID,
	// 		Type:       ev.Type,
	// 		Timestamp:  ev.Timestamp,
	// 		Payload:    ev.Payload,
	// 	}
	// }

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var last int64
		err := tx.Model(&domain.Event{}).
			Select("COALESCE(MAX(id), 0)").
			Where("workflow_id = ?", workflowID).
			Scan(&last).Error
		if err != nil {
			return err
		}
		if last != expectedLastID {
			return ErrConcurrentWrite
		}

		if err := tx.Create(&events).Error; err != nil {
			// dois escritores passaram na checagem ao mesmo tempo: a chave primária barra um deles
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrConcurrentWrite
			}
			return err
		}
		return nil
	})
}
