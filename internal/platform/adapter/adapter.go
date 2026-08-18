package adapter

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Notification struct {
	ID          string
	Channel     string
	To          string
	Subject     string
	Body        string
	CreatedAt   time.Time
	DeliveredAt *time.Time
	Attempts    int
	LastError   string
}

type NotificationAdapter interface {
	Send(ctx context.Context, channel string, to string, subject string, body string) (*Notification, error)
	List(ctx context.Context) ([]*Notification, error)
}

type LocalNotificationAdapter struct {
	mu  sync.Mutex
	log []*Notification
}

func NewLocalNotificationAdapter() *LocalNotificationAdapter {
	return &LocalNotificationAdapter{}
}

func (a *LocalNotificationAdapter) Send(ctx context.Context, channel string, to string, subject string, body string) (*Notification, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := &Notification{
		ID:        fmt.Sprintf("notif-%d", len(a.log)+1),
		Channel:   channel,
		To:        to,
		Subject:   subject,
		Body:      body,
		CreatedAt: time.Now().UTC(),
	}
	now := time.Now().UTC()
	n.DeliveredAt = &now
	n.Attempts = 1
	a.log = append(a.log, n)
	return n, nil
}

func (a *LocalNotificationAdapter) List(ctx context.Context) ([]*Notification, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*Notification, len(a.log))
	for i, item := range a.log {
		cp := *item
		if item.DeliveredAt != nil {
			at := *item.DeliveredAt
			cp.DeliveredAt = &at
		}
		out[i] = &cp
	}
	return out, nil
}

type Callback struct {
	ID        string
	Event     string
	URL       string
	Payload   string
	Status    string
	Attempts  int
	CreatedAt time.Time
}

type CallbackAdapter interface {
	Dispatch(ctx context.Context, event string, url string, payload string) (*Callback, error)
	List(ctx context.Context) ([]*Callback, error)
}

type LocalCallbackAdapter struct {
	mu  sync.Mutex
	log []*Callback
}

func NewLocalCallbackAdapter() *LocalCallbackAdapter {
	return &LocalCallbackAdapter{}
}

func (a *LocalCallbackAdapter) Dispatch(ctx context.Context, event string, url string, payload string) (*Callback, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := &Callback{
		ID:        fmt.Sprintf("cb-%d", len(a.log)+1),
		Event:     event,
		URL:       url,
		Payload:   payload,
		Status:    "delivered",
		Attempts:  1,
		CreatedAt: time.Now().UTC(),
	}
	a.log = append(a.log, c)
	return c, nil
}

func (a *LocalCallbackAdapter) List(ctx context.Context) ([]*Callback, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*Callback, len(a.log))
	for i, item := range a.log {
		cp := *item
		out[i] = &cp
	}
	return out, nil
}

type ScheduledEvent struct {
	ID        string
	FireAt    time.Time
	Event     string
	Payload   string
	Fired     bool
	CreatedAt time.Time
}

type SchedulerAdapter interface {
	Schedule(ctx context.Context, fireAt time.Time, event string, payload string) (*ScheduledEvent, error)
	List(ctx context.Context) ([]*ScheduledEvent, error)
	Tick(ctx context.Context, now time.Time) ([]*ScheduledEvent, error)
}

type LocalSchedulerAdapter struct {
	mu  sync.Mutex
	log []*ScheduledEvent
}

func NewLocalSchedulerAdapter() *LocalSchedulerAdapter {
	return &LocalSchedulerAdapter{}
}

func (a *LocalSchedulerAdapter) Schedule(ctx context.Context, fireAt time.Time, event string, payload string) (*ScheduledEvent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	e := &ScheduledEvent{
		ID:        fmt.Sprintf("sch-%d", len(a.log)+1),
		FireAt:    fireAt,
		Event:     event,
		Payload:   payload,
		CreatedAt: time.Now().UTC(),
	}
	a.log = append(a.log, e)
	return e, nil
}

func (a *LocalSchedulerAdapter) List(ctx context.Context) ([]*ScheduledEvent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*ScheduledEvent, len(a.log))
	for i, item := range a.log {
		cp := *item
		out[i] = &cp
	}
	return out, nil
}

func (a *LocalSchedulerAdapter) Tick(ctx context.Context, now time.Time) ([]*ScheduledEvent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var fired []*ScheduledEvent
	for _, e := range a.log {
		if !e.Fired && now.After(e.FireAt) {
			e.Fired = true
			fired = append(fired, e)
		}
	}
	return fired, nil
}
