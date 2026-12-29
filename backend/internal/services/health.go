// Package services holds business logic. Handlers call services; services call
// repositories and external integrations.
package services

import (
	"context"
	"fmt"
	"time"
)

const readinessTimeout = 2 * time.Second

// Pinger is the database capability required by readiness checks.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthService implements liveness and readiness checks.
type HealthService struct {
	pinger Pinger
}

// NewHealthService creates a HealthService.
func NewHealthService(pinger Pinger) *HealthService {
	return &HealthService{pinger: pinger}
}

// Ready verifies that dependencies are reachable within a short timeout.
func (s *HealthService) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, readinessTimeout)
	defer cancel()
	if err := s.pinger.Ping(ctx); err != nil {
		return fmt.Errorf("database readiness check: %w", err)
	}
	return nil
}
