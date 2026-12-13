// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"

	"github.com/google/uuid"
)

type (
	// Action represents a registered resource action exposed by a service.
	Action struct {
		ID        uuid.UUID
		Service   Service
		Namespace string
		Resource  string
		Action    string
		Summary   string
		Updated   time.Time
		Created   time.Time
	}
)
