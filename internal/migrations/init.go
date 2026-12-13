// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// ControllerInit creates initial tables and indexes.
func ControllerInit() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "controller_init",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS controller_services (
					id UUID PRIMARY KEY,
					name TEXT NOT NULL,
					version TEXT NOT NULL,
					system_flag BOOLEAN NOT NULL,
					platform_flag BOOLEAN NOT NULL,
					service_descriptors BYTEA NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT uq_controller_services_name
						UNIQUE (name),

					CONSTRAINT chk_controller_services_name
						CHECK (trim(name) <> ''),

					CONSTRAINT chk_controller_services_version
						CHECK (trim(version) <> ''),

					CONSTRAINT chk_controller_services_service_descriptors
						CHECK (octet_length(service_descriptors) > 0)
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS controller_actions (
					id UUID PRIMARY KEY,
					service_id UUID NOT NULL,
					namespace TEXT NOT NULL,
					resource TEXT NOT NULL,
					action TEXT NOT NULL,
					summary TEXT NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT fk_controller_actions_service_id
						FOREIGN KEY (service_id)
						REFERENCES controller_services(id)
						ON DELETE CASCADE,

					CONSTRAINT uq_controller_actions
						UNIQUE (
							service_id,
							namespace,
							resource,
							action
						),

					CONSTRAINT chk_controller_actions_namespace
						CHECK (trim(namespace) <> ''),

					CONSTRAINT chk_controller_actions_resource
						CHECK (trim(resource) <> ''),

					CONSTRAINT chk_controller_actions_action
						CHECK (trim(action) <> '')
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS controller_methods (
					action_id UUID PRIMARY KEY,
					method TEXT NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT uq_controller_methods_method
						UNIQUE (method),

					CONSTRAINT chk_controller_methods_method
						CHECK (trim(method) <> ''),

					CONSTRAINT fk_controller_methods_action_id
						FOREIGN KEY (action_id)
						REFERENCES controller_actions(id)
						ON DELETE CASCADE
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS controller_instances (
					id UUID PRIMARY KEY,
					service_id UUID NOT NULL,
					status TEXT NOT NULL,
					host TEXT NOT NULL,
					port INTEGER NOT NULL,
					last_heartbeat TIMESTAMPTZ NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT fk_controller_instances_service_id
						FOREIGN KEY (service_id)
						REFERENCES controller_services(id)
						ON DELETE CASCADE,

					CONSTRAINT chk_controller_instances_status
						CHECK (
							status IN (
								'INSTANCE_STATUS_ACTIVE',
								'INSTANCE_STATUS_STALE'
							)
						),

					CONSTRAINT chk_controller_instances_host
						CHECK (trim(host) <> ''),

					CONSTRAINT chk_controller_instances_port
    					CHECK (port BETWEEN 1 AND 65535)
				);

				CREATE INDEX IF NOT EXISTS idx_controller_instances_service_status
					ON controller_instances (service_id, status);

				CREATE INDEX IF NOT EXISTS idx_controller_instances_status_heartbeat
					ON controller_instances (status, last_heartbeat);
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if err := tx.Exec(`
				DROP TABLE IF EXISTS controller_instances;
				DROP TABLE IF EXISTS controller_methods;
				DROP TABLE IF EXISTS controller_actions;
				DROP TABLE IF EXISTS controller_services;
			`).Error; err != nil {
				return err
			}

			return nil
		},
	}
}
