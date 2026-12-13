// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"go.microcore.dev/controller-service/pkg/adapter/outbound/actions/repository/postgres/model"
	"go.microcore.dev/controller-service/pkg/domain"
	"go.microcore.dev/controller-service/pkg/port/outbound/actions/repository"
	"go.microcore.dev/runtime/db/postgres"
	"gorm.io/gorm"
)

type (
	// AdapterConfig provides templates repository adapter configuration.
	AdapterConfig struct {
		Logger          *slog.Logger
		PostgresManager postgres.Manager
	}

	adapter struct {
		logger          *slog.Logger
		postgresManager postgres.Manager
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		logger:          config.Logger,
		postgresManager: config.PostgresManager,
	}
}

func (a *adapter) Create(
	ctx context.Context,
	data repository.CreateData,
) (*domain.Action, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Action{
		ID:        uuid.New(),
		ServiceID: data.ServiceID,
		Namespace: data.Namespace,
		Resource:  data.Resource,
		Action:    data.Action,
		Summary:   data.Summary,
		Updated:   now,
		Created:   now,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Create(&obj)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return nil, err
		}

		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	action, err := a.Get(ctx, obj.ID)
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}

	return action, nil
}

func (a *adapter) Search(
	ctx context.Context,
	data repository.SearchData,
) ([]domain.Action, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by id
	if len(data.ID) > 0 {
		query = query.Where("id IN ?", data.ID)
	}

	// Search by service_id
	if len(data.ServiceID) > 0 {
		query = query.Where("service_id IN ?", data.ServiceID)
	}

	// Search by namespace
	if len(data.Namespace) > 0 {
		query = query.Where("namespace IN ?", data.Namespace)
	}

	// Search by resource
	if len(data.Resource) > 0 {
		query = query.Where("resource IN ?", data.Resource)
	}

	// Search by action
	if len(data.Action) > 0 {
		query = query.Where("action IN ?", data.Action)
	}

	items := []model.Action{}

	// Get items from database
	if err := query.
		Preload("Service").
		Order("id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.Action, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Action, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Action

	// Get item from database
	if err := query.
		Preload("Service").
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrActionNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapObj(&item), nil
}

func (a *adapter) Update(
	ctx context.Context,
	id uuid.UUID,
	data repository.UpdateData,
) error {
	fields := make(map[string]any)

	// Update field service_id
	if data.ServiceID != nil {
		fields["service_id"] = *data.ServiceID
	}

	// Update field namespace
	if data.Namespace != nil {
		fields["namespace"] = *data.Namespace
	}

	// Update field resource
	if data.Resource != nil {
		fields["resource"] = *data.Resource
	}

	// Update field action
	if data.Action != nil {
		fields["action"] = *data.Action
	}

	// Update field summary
	if data.Summary != nil {
		fields["summary"] = *data.Summary
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Action{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrActionNotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Action{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrActionNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.Action) *domain.Action {
	if mod == nil {
		return nil
	}

	return &domain.Action{
		ID: mod.ID,
		Service: domain.Service{
			ID:                 mod.Service.ID,
			Name:               mod.Service.Name,
			Version:            mod.Service.Version,
			SystemFlag:         mod.Service.SystemFlag,
			PlatformFlag:       mod.Service.PlatformFlag,
			ServiceDescriptors: mod.Service.ServiceDescriptors,
			Updated:            mod.Service.Updated,
			Created:            mod.Service.Created,
		},
		Namespace: mod.Namespace,
		Resource:  mod.Resource,
		Action:    mod.Action,
		Summary:   mod.Summary,
		Updated:   mod.Updated,
		Created:   mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "fk_controller_actions_service_id":
			return repository.ErrServiceNotFound
		case "uq_controller_actions":
			return repository.ErrActionAlreadyExists
		case "chk_controller_actions_namespace":
			return repository.ErrInvalidNamespace
		case "chk_controller_actions_resource":
			return repository.ErrInvalidResource
		case "chk_controller_actions_action":
			return repository.ErrInvalidAction
		default:
			return err
		}
	}

	return nil
}
