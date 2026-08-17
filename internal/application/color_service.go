package application

import (
	"context"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/google/uuid"
)

type ColorCardService struct {
	cards  domain.ColorCardRepository
	audits domain.AuditRepository
}

func NewColorCardService(c domain.ColorCardRepository, a domain.AuditRepository) *ColorCardService {
	return &ColorCardService{cards: c, audits: a}
}

type CreateColorCardInput struct {
	Name     string
	Code     string
	HexValue string
	RGBValue string
	Crafts   []domain.Craft
}

func (s *ColorCardService) Create(ctx context.Context, in CreateColorCardInput) (*domain.ColorCard, error) {
	if in.Name == "" || in.Code == "" || in.HexValue == "" {
		return nil, domain.ErrInvalidArgument
	}
	card := &domain.ColorCard{
		ID:        "color-" + uuid.NewString(),
		Name:      in.Name,
		Code:      in.Code,
		HexValue:  in.HexValue,
		RGBValue:  in.RGBValue,
		Crafts:    in.Crafts,
		Status:    "active",
		Version:   1,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := s.cards.Create(ctx, card); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionCreate, "color_card", card.ID, "color card created")
	return card, nil
}

func (s *ColorCardService) Get(ctx context.Context, id string) (*domain.ColorCard, error) {
	return s.cards.Get(ctx, id)
}

func (s *ColorCardService) List(ctx context.Context, filter domain.ColorCardFilter) ([]*domain.ColorCard, int64, error) {
	return s.cards.List(ctx, filter)
}

func (s *ColorCardService) Update(ctx context.Context, id, name, hex, rgb string, crafts []domain.Craft) (*domain.ColorCard, error) {
	card, err := s.cards.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := card.Update(name, hex, rgb, crafts); err != nil {
		return nil, err
	}
	if err := s.cards.Update(ctx, card); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "color_card", card.ID, "color card updated")
	return card, nil
}

func (s *ColorCardService) Delete(ctx context.Context, id string) error {
	if err := s.cards.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.audit(ctx, AuditActionDelete, "color_card", id, "color card deleted")
	return nil
}

func (s *ColorCardService) audit(ctx context.Context, action AuditAction, resource, id, detail string) error {
	actor := ActorFromContext(ctx)
	rid := RequestIDFromContext(ctx)
	actorID := "system"
	if actor != nil {
		actorID = actor.ID
	}
	return s.audits.Append(ctx, &domain.AuditEntry{
		ID:         "audit-" + uuid.NewString(),
		RequestID:  rid,
		ActorID:    actorID,
		Action:     action,
		Resource:   resource,
		ResourceID: id,
		Detail:     detail,
		OccurredAt: time.Now().UTC(),
	})
}
