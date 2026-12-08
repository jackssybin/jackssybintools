package resource

import (
	"context"
	"fmt"
)

type StaticPublisher interface {
	Publish(context.Context, string, *int64) error
}

type Service struct {
	store     *Store
	publisher StaticPublisher
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func (s *Service) SetPublisher(publisher StaticPublisher) {
	s.publisher = publisher
}

func (s *Service) Store() *Store {
	return s.store
}

func (s *Service) ChangeStatus(ctx context.Context, id int64, status string, userID *int64, requestID string) error {
	if s.publisher == nil {
		return fmt.Errorf("static publisher is not configured")
	}
	item, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	previous := item.Status
	if err := s.store.SetStatus(ctx, id, status, userID, requestID); err != nil {
		return err
	}
	if err := s.publisher.Publish(ctx, "resource."+status, &id); err != nil {
		_ = s.store.SetStatus(ctx, id, previous, userID, requestID)
		return err
	}
	return nil
}
