package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/WelintonJunior/tempogo/domain"
	"github.com/WelintonJunior/tempogo/repositories"
	"gorm.io/gorm"
)

// AlreadyRunningError diz que já existe um workflow em execução com a mesma chave.
// Traz o ID dele para o cliente poder consultá-lo.
type AlreadyRunningError struct {
	WorkflowID int64
}

func (e *AlreadyRunningError) Error() string {
	return fmt.Sprintf("já existe um workflow em execução com essa chave (workflow_id=%d)", e.WorkflowID)
}

type WorkflowService struct {
	db        *gorm.DB
	workflows *repositories.WorkflowRepository
	events    *repositories.EventRepository
	tasks     *repositories.TaskRepository
}

func NewWorkflowService(db *gorm.DB) *WorkflowService {
	return &WorkflowService{
		db:        db,
		workflows: repositories.NewWorkflowRepository(db),
		events:    repositories.NewEventRepository(db),
		tasks:     repositories.NewTaskRepository(db),
	}
}

// Start inicia um workflow. Em UMA transação:
//  1. cria o workflow (o banco gera o ID),
//  2. grava o evento 1 (WorkflowStarted),
//  3. agenda a primeira tarefa.
//
// Se qualquer passo falhar, nada fica gravado.
//
// Erros possíveis: *ValidationError, *AlreadyRunningError, ou um erro interno.
func (s *WorkflowService) Start(ctx context.Context, in StartWorkflowInput) (*domain.Workflow, error) {
	in, err := ValidateStart(in)
	if err != nil {
		return nil, err
	}

	wf := domain.Workflow{
		Type:   in.WorkflowType,
		Status: domain.WorkflowStatusRunning,
	}
	if in.WorkflowKey != "" {
		key := in.WorkflowKey
		wf.Key = &key
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.workflows.WithTx(tx).Create(ctx, &wf); err != nil {
			return err
		}

		ev, err := domain.NewEvent(1, wf.ID, domain.WorkflowStarted, domain.WorkflowStartedPayload{
			WorkflowType: in.WorkflowType,
			WorkflowKey:  in.WorkflowKey,
			Input:        in.Input,
		})
		if err != nil {
			return err
		}
		if err := s.events.WithTx(tx).Append(ctx, wf.ID, 0, []domain.Event{ev}); err != nil {
			return err
		}

		task := domain.Task{
			WorkflowID:  wf.ID,
			Queue:       domain.DefaultQueue,
			Kind:        domain.TaskKindWorkflow,
			Status:      domain.TaskPending,
			ScheduledAt: time.Now().UTC(),
		}
		return s.tasks.WithTx(tx).Create(ctx, &task)
	})
	if err != nil {
		// A transação já foi desfeita. Se o motivo foi a chave repetida, descobrimos quem a está usando.
		// (Essa consulta fica FORA da transação: no Postgres, depois de um erro ela não aceita mais comandos.)
		if in.WorkflowKey != "" && errors.Is(err, gorm.ErrDuplicatedKey) {
			if existing, findErr := s.workflows.FindRunningByKey(ctx, in.WorkflowKey); findErr == nil {
				return nil, &AlreadyRunningError{WorkflowID: existing.ID}
			}
		}
		return nil, fmt.Errorf("iniciar workflow: %w", err)
	}

	return &wf, nil
}
