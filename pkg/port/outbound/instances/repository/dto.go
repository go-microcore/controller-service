// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"time"

	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// CreateData contains data to create an instance record.
	CreateData struct {
		ServiceID     uuid.UUID
		Status        domain.InstanceStatus
		Host          string
		Port          uint32
		LastHeartbeat time.Time
	}

	// SearchData contains filters for searching instances.
	SearchData struct {
		ID        []uuid.UUID
		ServiceID []uuid.UUID
		Status    []domain.InstanceStatus
		Host      []string
		Port      []uint32
	}

	// UpdateData contains fields for updating an instance.
	UpdateData struct {
		ServiceID     *uuid.UUID
		Status        *domain.InstanceStatus
		Host          *string
		Port          *uint32
		LastHeartbeat *time.Time
	}

	// CleanupData contains configuration for cleaning up inactive controller
	// instances and services.
	CleanupData struct {
		StaleTimeout  time.Duration
		DeleteTimeout time.Duration
	}

	// CleanupResult contains the number of controller instances and services
	// affected by a cleanup operation.
	CleanupResult struct {
		// StaleCount is the number of active instances marked as stale.
		StaleCount int64

		// DeletedInstanceCount is the number of stale instances removed.
		DeletedInstanceCount int64

		// DeletedServiceCount is the number of services removed after all their
		// registered instances have been deleted.
		DeletedServiceCount int64
	}
)
