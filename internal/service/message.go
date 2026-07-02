package service

import (
	"context"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// MessageService encapsulates business logic for the admin message endpoints
// (Req 13).
type MessageService struct {
	messages *repository.MessageRepository
}

// NewMessageService constructs a MessageService.
func NewMessageService(messages *repository.MessageRepository) *MessageService {
	return &MessageService{messages: messages}
}

// List returns all messages ordered by created_at descending (Req 13.1).
func (s *MessageService) List(ctx context.Context) ([]domain.Message, error) {
	return s.messages.List(ctx)
}

// MarkRead marks the message with the given ID as read (Req 13.3).
func (s *MessageService) MarkRead(ctx context.Context, id string) error {
	if err := s.messages.MarkRead(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("message not found")
		}
		return err
	}
	return nil
}

// Delete removes a message by ID (Req 13.4).
func (s *MessageService) Delete(ctx context.Context, id string) error {
	if err := s.messages.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("message not found")
		}
		return err
	}
	return nil
}
