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
	"go.microcore.dev/controller-service/pkg/adapter/outbound/services/repository/postgres/model"
	"go.microcore.dev/controller-service/pkg/domain"
	"go.microcore.dev/controller-service/pkg/port/outbound/services/repository"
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
) (*domain.Service, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Service{
		ID:                 uuid.New(),
		Name:               data.Name,
		Version:            data.Version,
		SystemFlag:         data.SystemFlag,
		PlatformFlag:       data.PlatformFlag,
		ServiceDescriptors: data.ServiceDescriptors,
		Updated:            now,
		Created:            now,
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

	return mapObj(&obj), nil
}

func (a *adapter) Search(
	ctx context.Context,
	data repository.SearchData,
) ([]domain.Service, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by id
	if len(data.ID) > 0 {
		query = query.Where("id IN ?", data.ID)
	}

	// Search by name
	if len(data.Name) > 0 {
		query = query.Where("name IN ?", data.Name)
	}

	// Search by version
	if len(data.Version) > 0 {
		query = query.Where("version IN ?", data.Version)
	}

	// Search by system_flag
	if len(data.SystemFlag) > 0 {
		query = query.Where("system_flag IN ?", data.SystemFlag)
	}

	// Search by platform_flag
	if len(data.PlatformFlag) > 0 {
		query = query.Where("platform_flag IN ?", data.PlatformFlag)
	}

	items := []model.Service{}

	// Get items from database
	if err := query.
		Order("id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.Service, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Service, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Service

	// Get item from database
	if err := query.
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrServiceNotFound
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

	// Update field name
	if data.Name != nil {
		fields["name"] = *data.Name
	}

	// Update field version
	if data.Version != nil {
		fields["version"] = *data.Version
	}

	// Update field system_flag
	if data.SystemFlag != nil {
		fields["system_flag"] = *data.SystemFlag
	}

	// Update field platform_flag
	if data.PlatformFlag != nil {
		fields["platform_flag"] = *data.PlatformFlag
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Service{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrServiceNotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Service{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrServiceNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.Service) *domain.Service {
	if mod == nil {
		return nil
	}

	return &domain.Service{
		ID:                 mod.ID,
		Name:               mod.Name,
		Version:            mod.Version,
		SystemFlag:         mod.SystemFlag,
		PlatformFlag:       mod.PlatformFlag,
		ServiceDescriptors: mod.ServiceDescriptors,
		Updated:            mod.Updated,
		Created:            mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "uq_controller_services_name":
			return repository.ErrServiceAlreadyExists
		case "chk_controller_services_name":
			return repository.ErrInvalidName
		case "chk_controller_services_version":
			return repository.ErrInvalidVersion
		case "chk_controller_services_service_descriptors":
			return repository.ErrInvalidServicesDescriptors
		default:
			return err
		}
	}

	return nil
}
