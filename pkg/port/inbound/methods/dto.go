// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package methods

import (
	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// SearchData contains the filters used to find methods.
	SearchData struct {
		ActionID []uuid.UUID
		Method   []string
	}

	// SearchResult contains the methods returned by a search query.
	SearchResult struct {
		Methods []domain.Method
	}
)
