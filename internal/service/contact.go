package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/middleware"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/notify"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// ContactService encapsulates the public contact-submission flow: validate the
// input, persist the Message, then fire a best-effort admin notification
// (Req 12.1–12.5).
type ContactService struct {
	messages *repository.MessageRepository
	notifier notify.Notifier
}

// NewContactService constructs a ContactService. The notifier is taken as the
// Notifier interface so it can be replaced with a spy in tests.
func NewContactService(messages *repository.MessageRepository, notifier notify.Notifier) *ContactService {
	return &ContactService{messages: messages, notifier: notifier}
}

// ContactInput holds the fields accepted for a contact submission.
type ContactInput struct {
	SenderName  string `json:"senderName"`
	SenderEmail string `json:"senderEmail"`
	Body        string `json:"body"`
}

// parse validates the input and converts it into a domain.Message. A malformed
// sender email or an empty/whitespace body yields a validation error so nothing
// is persisted (Req 12.2, 12.3).
func (s *ContactService) parse(input ContactInput) (*domain.Message, error) {
	name := strings.TrimSpace(input.SenderName)
	if name == "" {
		return nil, render.NewValidationError("senderName is required")
	}
	email := strings.TrimSpace(input.SenderEmail)
	if !domain.IsValidEmail(email) {
		return nil, render.NewValidationError("senderEmail must be a valid email address")
	}
	if strings.TrimSpace(input.Body) == "" {
		return nil, render.NewValidationError("body is required")
	}
	return &domain.Message{
		SenderName:  name,
		SenderEmail: email,
		Body:        input.Body,
	}, nil
}

// Create validates and persists a contact message (201), then invokes the
// notifier post-commit. A notifier failure is recorded via SetNotifyFailed and
// logged with the request-bound logger, but never fails the request — the
// persisted Message is retained either way (Req 12.1, 12.4, 12.5).
func (s *ContactService) Create(ctx context.Context, input ContactInput) (*domain.Message, error) {
	msg, err := s.parse(input)
	if err != nil {
		return nil, err
	}
	if err := s.messages.Create(ctx, msg); err != nil {
		return nil, err
	}

	s.notify(ctx, *msg)

	return msg, nil
}

// notify performs the best-effort admin notification after the Message has been
// committed. On failure it records notify_failed and logs the cause without
// affecting the caller's success path (Req 12.4, 12.5).
func (s *ContactService) notify(ctx context.Context, msg domain.Message) {
	if s.notifier == nil {
		return
	}

	logger := middleware.LoggerFrom(ctx)
	if err := s.notifier.Notify(ctx, msg); err != nil {
		logger.Error("contact notification failed",
			slog.String("messageId", msg.ID),
			slog.String("cause", err.Error()),
		)
		if updateErr := s.messages.SetNotifyFailed(ctx, msg.ID); updateErr != nil {
			logger.Error("failed to record contact notification failure",
				slog.String("messageId", msg.ID),
				slog.String("cause", updateErr.Error()),
			)
		}
	}
}
