// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package actions

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/controller-service/pkg/port/inbound/actions"
	"go.microcore.dev/controller-service/pkg/port/outbound/actions/repository"
)

type (
	// ServiceConfig provides actions service configuration.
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
func NewService(config *ServiceConfig) actions.Actions {
	return &service{
		logger:     config.Logger,
		repository: config.Repository,
	}
}

// Search returns actions matching the provided filters.
func (s *service) Search(
	ctx context.Context,
	data actions.SearchData,
) (*actions.SearchResult, error) {
	// Search actions
	items, err := s.repository.Search(
		ctx,
		repository.SearchData{
			ID:        data.ID,
			ServiceID: data.ServiceID,
			Namespace: data.Namespace,
			Resource:  data.Resource,
			Action:    data.Action,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make result
	res := &actions.SearchResult{
		Actions: items,
	}

	return res, nil
}
