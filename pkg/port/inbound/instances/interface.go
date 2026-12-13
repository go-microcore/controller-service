// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// Instances defines the instances service contract.
	Instances interface {
		Register(
			ctx context.Context,
			data RegisterData,
		) (*domain.Instance, error)

		Search(
			ctx context.Context,
			data SearchData,
		) (*SearchResult, error)

		Heartbeat(
			ctx context.Context,
			id uuid.UUID,
		) error

		CleanupWorker(
			ctx context.Context,
		)
	}
)
