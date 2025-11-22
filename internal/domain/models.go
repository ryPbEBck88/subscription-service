package domain

import "time"

type User struct {
	ID        int64
	Email     string
	CreatedAt time.Time
}

type Plan struct {
	ID           int64
	Name         string
	DurationDays int
	PriceCents   int
}

type Subscription struct {
	ID        int64
	UserID    int64
	PlanID    int64
	StartedAt time.Time
	ExpiresAt time.Time
	IsActive  bool
}
