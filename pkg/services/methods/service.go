// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package methods

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/controller-service/pkg/port/inbound/methods"
	"go.microcore.dev/controller-service/pkg/port/outbound/methods/repository"
)

type (
	// ServiceConfig provides methods service configuration.
	ServiceConfig struct {
		Logger     *slog.Logger
		Repository repository.Repository
	}

	service struct {
		logger     *slog.Logger
		repository repository.Repository
	}
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) methods.Methods {
	return &service{
		logger:     config.Logger,
		repository: config.Repository,
	}
}

// Search returns methods matching the provided filters.
func (s *service) Search(
	ctx context.Context,
	data methods.SearchData,
) (*methods.SearchResult, error) {
	// Search methods
	items, err := s.repository.Search(
		ctx,
		repository.SearchData{
			ActionID: data.ActionID,
			Method:   data.Method,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make result
	res := &methods.SearchResult{
		Methods: items,
	}

	return res, nil
}
