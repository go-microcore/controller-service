// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"github.com/google/uuid"
)

type (
	// CreateData contains data to create an action record.
	CreateData struct {
		ServiceID uuid.UUID
		Namespace string
		Resource  string
		Action    string
		Summary   string
	}

	// SearchData contains filters for searching actions.
	SearchData struct {
		ID        []uuid.UUID
		ServiceID []uuid.UUID
		Namespace []string
		Resource  []string
		Action    []string
	}

	// UpdateData contains fields for updating an action.
	UpdateData struct {
		ServiceID *uuid.UUID
		Namespace *string
		Resource  *string
		Action    *string
		Summary   *string
	}
)
