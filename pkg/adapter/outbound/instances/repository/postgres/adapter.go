// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"go.microcore.dev/controller-service/pkg/adapter/outbound/instances/repository/postgres/model"
	"go.microcore.dev/controller-service/pkg/domain"
	"go.microcore.dev/controller-service/pkg/port/outbound/instances/repository"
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
) (*domain.Instance, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Instance{
		ID:            uuid.New(),
		ServiceID:     data.ServiceID,
		Status:        data.Status,
		Host:          data.Host,
		Port:          data.Port,
		LastHeartbeat: data.LastHeartbeat.UTC(),
		Updated:       now,
		Created:       now,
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

	instance, err := a.Get(ctx, obj.ID)
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}

	return instance, nil
}

func (a *adapter) Search(
	ctx context.Context,
	data repository.SearchData,
) ([]domain.Instance, error) {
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

	// Search by status
	if len(data.Status) > 0 {
		query = query.Where("status IN ?", data.Status)
	}

	// Search by host
	if len(data.Host) > 0 {
		query = query.Where("host IN ?", data.Host)
	}

	// Search by port
	if len(data.Port) > 0 {
		query = query.Where("port IN ?", data.Port)
	}

	items := []model.Instance{}

	// Get items from database
	if err := query.
		Preload("Service").
		Order("id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.Instance, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return res, nil
}

func (a *adapter) Get(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Instance, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Instance

	// Get item from database
	if err := query.
		Preload("Service").
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrInstanceNotFound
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

	// Update field status
	if data.Status != nil {
		fields["status"] = *data.Status
	}

	// Update field host
	if data.Host != nil {
		fields["host"] = *data.Host
	}

	// Update field port
	if data.Port != nil {
		fields["port"] = *data.Port
	}

	// Update field status
	if data.Status != nil {
		fields["status"] = *data.Status
	}

	// Update field last_heartbeat
	if data.LastHeartbeat != nil {
		fields["last_heartbeat"] = *data.LastHeartbeat
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Instance{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrInstanceNotFound
	}

	return nil
}

func (a *adapter) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Instance{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrInstanceNotFound
	}

	return nil
}

// Cleanup updates and removes inactive controller instances and their services.
//
// The cleanup is performed in two stages within a single SQL statement:
//   - active instances whose last heartbeat is older than staleTimeout are
//     marked as stale;
//   - stale instances whose last heartbeat is older than deleteTimeout are
//     removed;
//   - services that no longer have any registered instances are removed.
//
// The stale instances marked during the current execution are not removed by
// the same statement. They become eligible for removal during a subsequent
// cleanup execution if their last heartbeat still exceeds deleteTimeout.
//
// The returned CleanupResult contains the number of instances marked as stale,
// the number of instances removed, and the number of services removed.
//
// Both staleTimeout and deleteTimeout must be greater than zero.
func (a *adapter) Cleanup(
	ctx context.Context,
	data repository.CleanupData,
) (*repository.CleanupResult, error) {
	// Validate stale timeout
	if data.StaleTimeout <= 0 {
		return nil, repository.ErrInvalidStaleTimeout
	}

	// Validate delete timeout
	if data.DeleteTimeout <= 0 {
		return nil, repository.ErrInvalidDeleteTimeout
	}

	query := `
		WITH stale_instances AS (
			UPDATE controller_instances
			SET
				status = @stale_status,
				updated = NOW()
			WHERE status = @active_status
			AND last_heartbeat < NOW() - make_interval(secs => @stale_timeout_seconds)
			RETURNING id
		),
		removed_instances AS (
			DELETE FROM controller_instances
			WHERE status = @stale_status
			AND last_heartbeat < NOW() - make_interval(secs => @delete_timeout_seconds)
			RETURNING service_id
		),
		removed_services AS (
			DELETE FROM controller_services
			WHERE NOT EXISTS (
				SELECT 1
				FROM controller_instances
				WHERE service_id = controller_services.id
			)
			RETURNING id
		)
		SELECT
			(SELECT COUNT(*) FROM stale_instances) AS stale_count,
			(SELECT COUNT(*) FROM removed_instances) AS deleted_instance_count,
			(SELECT COUNT(*) FROM removed_services) AS deleted_service_count;
	`

	var result struct {
		StaleCount           int64 `gorm:"column:stale_count"`
		DeletedInstanceCount int64 `gorm:"column:deleted_instance_count"`
		DeletedServiceCount  int64 `gorm:"column:deleted_service_count"`
	}

	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Raw(
			query,
			sql.Named("stale_status", domain.InstanceStatusStale),
			sql.Named("active_status", domain.InstanceStatusActive),
			sql.Named("stale_timeout_seconds", data.StaleTimeout.Seconds()),
			sql.Named("delete_timeout_seconds", data.DeleteTimeout.Seconds()),
		).
		Scan(&result)

	if transaction.Error != nil {
		return nil, fmt.Errorf("exec: %w", transaction.Error)
	}

	return new(repository.CleanupResult(result)), nil
}

// Helpers

func mapObj(mod *model.Instance) *domain.Instance {
	if mod == nil {
		return nil
	}

	return &domain.Instance{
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
		Status:        mod.Status,
		Host:          mod.Host,
		Port:          mod.Port,
		LastHeartbeat: mod.LastHeartbeat,
		Updated:       mod.Updated,
		Created:       mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "fk_controller_instances_service_id":
			return repository.ErrServiceNotFound
		case "chk_controller_instances_status":
			return repository.ErrInvalidStatus
		case "chk_controller_instances_host":
			return repository.ErrInvalidHost
		case "chk_controller_instances_port":
			return repository.ErrInvalidPort
		default:
			return err
		}
	}

	return nil
}
