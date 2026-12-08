package resource

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakePublisher struct {
	err   error
	calls int
}

func (p *fakePublisher) Publish(context.Context, string, *int64) error {
	p.calls++
	return p.err
}

func TestChangeStatusRollsBackFailedPublish(t *testing.T) {
	ctx := context.Background()
	store, _ := newTestStore(t, "")
	category, err := store.CreateCategory(ctx, "生活指南", "life-guide")
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.Create(ctx, validInput(category.ID), nil, "test-create")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddFile(ctx, item.ID, "指南.md", "md", strings.NewReader("contents"), nil, "test-file"); err != nil {
		t.Fatal(err)
	}
	publisher := &fakePublisher{err: errors.New("disk full")}
	service := NewService(store)
	service.SetPublisher(publisher)
	if err := service.ChangeStatus(ctx, item.ID, "published", nil, "test-publish"); err == nil {
		t.Fatal("expected publisher failure")
	}
	current, err := store.Get(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Status != "draft" {
		t.Fatalf("status after rollback = %q", current.Status)
	}
	publisher.err = nil
	if err := service.ChangeStatus(ctx, item.ID, "published", nil, "test-publish"); err != nil {
		t.Fatal(err)
	}
	if err := service.ChangeStatus(ctx, item.ID, "offline", nil, "test-offline"); err != nil {
		t.Fatal(err)
	}
	if publisher.calls != 3 {
		t.Fatalf("publisher calls = %d", publisher.calls)
	}
}
