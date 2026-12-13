// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// Repository defines the services repository contract.
	Repository interface {
		Create(
			ctx context.Context,
			data CreateData,
		) (*domain.Service, error)

		Search(
			ctx context.Context,
			data SearchData,
		) ([]domain.Service, error)

		Get(
			ctx context.Context,
			id uuid.UUID,
		) (*domain.Service, error)

		Update(
			ctx context.Context,
			id uuid.UUID,
			data UpdateData,
		) error

		Delete(
			ctx context.Context,
			id uuid.UUID,
		) error
	}
)
