// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package services

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/controller-service/pkg/port/inbound/services"
	"go.microcore.dev/controller-service/pkg/port/outbound/services/repository"
)

type (
	// ServiceConfig provides services service configuration.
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
func NewService(config *ServiceConfig) services.Services {
	return &service{
		logger:     config.Logger,
		repository: config.Repository,
	}
}

// Search returns services matching the provided filters.
func (s *service) Search(
	ctx context.Context,
	data services.SearchData,
) (*services.SearchResult, error) {
	// Search services
	items, err := s.repository.Search(
		ctx,
		repository.SearchData{
			ID:           data.ID,
			Name:         data.Name,
			Version:      data.Version,
			SystemFlag:   data.SystemFlag,
			PlatformFlag: data.PlatformFlag,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make result
	res := &services.SearchResult{
		Services: items,
	}

	return res, nil
}
