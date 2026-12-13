// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"github.com/google/uuid"
)

type (
	// CreateData contains the fields required to create an service record.
	CreateData struct {
		Name               string
		Version            string
		SystemFlag         bool
		PlatformFlag       bool
		ServiceDescriptors []byte
	}

	// SearchData contains the filters used to query service records.
	SearchData struct {
		ID           []uuid.UUID
		Name         []string
		Version      []string
		SystemFlag   []bool
		PlatformFlag []bool
	}

	// UpdateData contains the fields allowed to update an service record.
	UpdateData struct {
		Name         *string
		Version      *string
		SystemFlag   *bool
		PlatformFlag *bool
	}
)
