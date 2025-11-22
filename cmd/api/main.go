package main

import (
	"fmt"
	"time"

	"example.com/subscription-service/internal/domain"
)


func main() {
	now := time.Now()

	user := domain.User{
		ID:        1,
		Email:     "example@email.com",
		CreatedAt: now
	}

	plan := domain.Plan{
		ID:           1,
		Name:         "Alex",
		DurationDays: 30,
		PriceCents:   200,
	}

	subscription := domain.Subscription{
		ID:        1,
		UserID:    user.ID,
		PlanID:    plan.ID,
		StartedAt: now,
		ExpiresAt: now.Add(time.Duration(plan.DurationDays) * 24 * time.Hour),
		IsActive:  true,
	}

	fmt.Printf("user: %v\n", user)
	fmt.Printf("plan: %v\n", plan)
	fmt.Printf("subscription: %v\n", subscription)
}
