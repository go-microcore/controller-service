// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"github.com/google/uuid"
)

type (
	// CreateData contains data to create an method record.
	CreateData struct {
		ActionID uuid.UUID
		Method   string
	}

	// SearchData contains filters for searching methods.
	SearchData struct {
		ActionID []uuid.UUID
		Method   []string
	}

	// UpdateData contains fields for updating an method.
	UpdateData struct {
		Method *string
	}
)
