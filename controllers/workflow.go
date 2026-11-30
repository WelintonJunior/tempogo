package controllers

import (
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/WelintonJunior/tempogo/services"
	"github.com/gofiber/fiber/v3"
)

type WorkflowController struct {
	service *services.WorkflowService
}

func NewWorkflowController(service *services.WorkflowService) *WorkflowController {
	return &WorkflowController{service: service}
}

// startWorkflowRequest é o que o CLIENTE envia. É separado do WorkflowStartedPayload
// (o que fica gravado no histórico) para poder mudar a API sem mexer em eventos antigos.
type startWorkflowRequest struct {
	WorkflowType string          `json:"workflow_type"`
	WorkflowKey  string          `json:"workflow_key"`
	Input        json.RawMessage `json:"input"`
}

type startWorkflowResponse struct {
	WorkflowID  int64     `json:"workflow_id"`
	WorkflowKey *string   `json:"workflow_key,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type errorBody struct {
	Code       string                `json:"code"`
	Message    string                `json:"message"`
	Fields     []services.FieldError `json:"fields,omitempty"`
	WorkflowID *int64                `json:"workflow_id,omitempty"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

// StartWorkflow trata POST /v1/workflows.
//
//	201 Created   workflow iniciado
//	400           corpo inválido ou campos inválidos (lista os campos)
//	409 Conflict  já existe workflow em execução com a mesma workflow_key
//	500           erro interno (sem detalhes do banco na resposta)
func (w *WorkflowController) StartWorkflow() fiber.Handler {
	return func(c fiber.Ctx) error {
		var req startWorkflowRequest
		if err := c.Bind().JSON(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(errorResponse{Error: errorBody{
				Code:    "invalid_body",
				Message: "corpo da requisição inválido: envie um JSON",
			}})
		}

		wf, err := w.service.Start(c.Context(), services.StartWorkflowInput{
			WorkflowType: req.WorkflowType,
			WorkflowKey:  req.WorkflowKey,
			Input:        req.Input,
		})

		var validationErr *services.ValidationError
		var runningErr *services.AlreadyRunningError

		switch {
		case errors.As(err, &validationErr):
			return c.Status(fiber.StatusBadRequest).JSON(errorResponse{Error: errorBody{
				Code:    "validation_error",
				Message: "um ou mais campos são inválidos",
				Fields:  validationErr.Fields,
			}})

		case errors.As(err, &runningErr):
			id := runningErr.WorkflowID
			return c.Status(fiber.StatusConflict).JSON(errorResponse{Error: errorBody{
				Code:       "workflow_already_running",
				Message:    "já existe um workflow em execução com essa workflow_key",
				WorkflowID: &id,
			}})

		case err != nil:
			log.Printf("erro ao iniciar workflow: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(errorResponse{Error: errorBody{
				Code:    "internal_error",
				Message: "erro interno ao iniciar o workflow",
			}})
		}

		return c.Status(fiber.StatusCreated).JSON(startWorkflowResponse{
			WorkflowID:  wf.ID,
			WorkflowKey: wf.Key,
			Status:      string(wf.Status),
			CreatedAt:   wf.CreatedAt,
		})
	}
}
