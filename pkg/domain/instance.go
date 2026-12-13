// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"

	"github.com/google/uuid"
)

type (
	// Instance represents a registered instance exposed by a service.
	Instance struct {
		ID            uuid.UUID
		Service       Service
		Status        InstanceStatus
		Host          string
		Port          uint32
		LastHeartbeat time.Time
		Updated       time.Time
		Created       time.Time
	}

	// InstanceStatus is the instance status.
	InstanceStatus string
)

const (
	// InstanceStatusActive indicates the active instance status.
	InstanceStatusActive InstanceStatus = "INSTANCE_STATUS_ACTIVE"
	// InstanceStatusStale indicates the stale instance status.
	InstanceStatusStale InstanceStatus = "INSTANCE_STATUS_STALE"
)
