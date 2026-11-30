package controllers

import (
	"github.com/WelintonJunior/tempogo/domain"
	"github.com/WelintonJunior/tempogo/repositories"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type WorkflowController struct {
	eventRepository repositories.EventRepository
}

func NewWorkFlowController(db *gorm.DB) *WorkflowController {
	return &WorkflowController{
		eventRepository: *repositories.NewEventRepository(db),
	}
}

func (w *WorkflowController) StartWorkFlow() fiber.Handler {
	return func(c fiber.Ctx) error {

		var req domain.WorkflowStartedPayload

		if err := c.Bind().Body(req); err != nil {
			return err
		}

		event := &domain.Event{
			Type:    domain.Type(req.WorkflowType),
			Payload: req.Input,
		}

		w.eventRepository.Append(c, req.WorkflowKey)

		return nil
	}
}
