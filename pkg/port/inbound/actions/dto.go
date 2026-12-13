// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package actions

import (
	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// SearchData contains the filters used to find actions.
	SearchData struct {
		ID        []uuid.UUID
		ServiceID []uuid.UUID
		Namespace []string
		Resource  []string
		Action    []string
	}

	// SearchResult contains the actions returned by a search query.
	SearchResult struct {
		Actions []domain.Action
	}
)
