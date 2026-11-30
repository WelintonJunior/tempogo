package repositories

import (
	"context"
	"errors"

	"github.com/WelintonJunior/tempogo/domain"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("não encontrado")

type WorkflowRepository struct {
	db *gorm.DB
}

func NewWorkflowRepository(db *gorm.DB) *WorkflowRepository {
	return &WorkflowRepository{db: db}
}

func (r *WorkflowRepository) WithTx(tx *gorm.DB) *WorkflowRepository {
	return &WorkflowRepository{db: tx}
}

// Create grava o workflow e preenche wf.ID com o número gerado pelo banco.
// Se já existe um workflow EM EXECUÇÃO com a mesma chave, devolve gorm.ErrDuplicatedKey.
func (r *WorkflowRepository) Create(ctx context.Context, wf *domain.Workflow) error {
	return r.db.WithContext(ctx).Create(wf).Error
}

// FindRunningByKey busca o workflow em execução que usa a chave.
func (r *WorkflowRepository) FindRunningByKey(ctx context.Context, key string) (*domain.Workflow, error) {
	var wf domain.Workflow
	err := r.db.WithContext(ctx).
		Where("workflow_key = ? AND status = ?", key, domain.WorkflowStatusRunning).
		First(&wf).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &wf, nil
}
