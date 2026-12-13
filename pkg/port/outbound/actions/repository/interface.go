// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// Repository defines the actions repository contract.
	Repository interface {
		Create(
			ctx context.Context,
			data CreateData,
		) (*domain.Action, error)

		Search(
			ctx context.Context,
			data SearchData,
		) ([]domain.Action, error)

		Get(
			ctx context.Context,
			id uuid.UUID,
		) (*domain.Action, error)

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
