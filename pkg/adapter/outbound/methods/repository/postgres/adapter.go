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
	"go.microcore.dev/controller-service/pkg/adapter/outbound/methods/repository/postgres/model"
	"go.microcore.dev/controller-service/pkg/domain"
	"go.microcore.dev/controller-service/pkg/port/outbound/methods/repository"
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
) (*domain.Method, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Method{
		ActionID: data.ActionID,
		Method:   data.Method,
		Updated:  now,
		Created:  now,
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

	method, err := a.Get(ctx, obj.ActionID)
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}

	return method, nil
}

func (a *adapter) Search(
	ctx context.Context,
	data repository.SearchData,
) ([]domain.Method, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by action_id
	if len(data.ActionID) > 0 {
		query = query.Where("action_id IN ?", data.ActionID)
	}

	// Search by method
	if len(data.Method) > 0 {
		query = query.Where("method IN ?", data.Method)
	}

	items := []model.Method{}

	// Get items from database
	if err := query.
		Preload("Action").
		Preload("Action.Service").
		Order("action_id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.Method, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	actionID uuid.UUID,
) (*domain.Method, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("action_id = ?", actionID)

	var item model.Method

	// Get item from database
	if err := query.
		Preload("Action").
		Preload("Action.Service").
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrMethodNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapObj(&item), nil
}

func (a *adapter) Update(
	ctx context.Context,
	actionID uuid.UUID,
	data repository.UpdateData,
) error {
	fields := make(map[string]any)

	// Update field method
	if data.Method != nil {
		fields["method"] = *data.Method
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Method{}).
		Where("action_id = ?", actionID).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrMethodNotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	actionID uuid.UUID,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Method{}, "action_id = ?", actionID)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrMethodNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.Method) *domain.Method {
	if mod == nil {
		return nil
	}

	return &domain.Method{
		Action: domain.Action{
			ID: mod.Action.ID,
			Service: domain.Service{
				ID:                 mod.Action.Service.ID,
				Name:               mod.Action.Service.Name,
				Version:            mod.Action.Service.Version,
				SystemFlag:         mod.Action.Service.SystemFlag,
				PlatformFlag:       mod.Action.Service.PlatformFlag,
				ServiceDescriptors: mod.Action.Service.ServiceDescriptors,
				Updated:            mod.Action.Service.Updated,
				Created:            mod.Action.Service.Created,
			},
			Namespace: mod.Action.Namespace,
			Resource:  mod.Action.Resource,
			Action:    mod.Action.Action,
			Updated:   mod.Action.Updated,
			Created:   mod.Action.Created,
		},
		Method:  mod.Method,
		Updated: mod.Updated,
		Created: mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "uq_controller_methods_method":
			return repository.ErrMethodAlreadyExists
		case "chk_controller_methods_method":
			return repository.ErrInvalidMethod
		case "fk_controller_methods_action_id":
			return repository.ErrInvalidAction
		default:
			return err
		}
	}

	return nil
}
