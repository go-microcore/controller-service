// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// Repository defines the instances repository contract.
	Repository interface {
		Create(
			ctx context.Context,
			data CreateData,
		) (*domain.Instance, error)

		Search(
			ctx context.Context,
			data SearchData,
		) ([]domain.Instance, error)

		Get(
			ctx context.Context,
			id uuid.UUID,
		) (*domain.Instance, error)

		Update(
			ctx context.Context,
			id uuid.UUID,
			data UpdateData,
		) error

		Delete(
			ctx context.Context,
			id uuid.UUID,
		) error

		Cleanup(
			ctx context.Context,
			data CleanupData,
		) (*CleanupResult, error)
	}
)
