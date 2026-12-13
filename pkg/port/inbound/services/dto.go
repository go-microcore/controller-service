// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package services

import (
	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// SearchData contains the filters used to find services.
	SearchData struct {
		ID           []uuid.UUID
		Name         []string
		Version      []string
		SystemFlag   []bool
		PlatformFlag []bool
	}

	// SearchResult contains the services returned by a search query.
	SearchResult struct {
		Services []domain.Service
	}
)
