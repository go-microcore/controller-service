// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// Repository defines the methods repository contract.
	Repository interface {
		Create(
			ctx context.Context,
			data CreateData,
		) (*domain.Method, error)

		Search(
			ctx context.Context,
			data SearchData,
		) ([]domain.Method, error)

		Get(
			ctx context.Context,
			actionID uuid.UUID,
		) (*domain.Method, error)

		Update(
			ctx context.Context,
			actionID uuid.UUID,
			data UpdateData,
		) error

		Delete(
			ctx context.Context,
			actionID uuid.UUID,
		) error
	}
)
