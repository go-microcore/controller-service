// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"github.com/google/uuid"
	services "go.microcore.dev/controller-service/pkg/adapter/outbound/services/repository/postgres/model"
	"go.microcore.dev/controller-service/pkg/domain"
)

type (
	// Instance represents a action stored in the database.
	Instance struct {
		ID            uuid.UUID             `gorm:"column:id"`
		ServiceID     uuid.UUID             `gorm:"column:service_id"`
		Service       services.Service      `gorm:"foreignKey:ID;references:ServiceID"`
		Status        domain.InstanceStatus `gorm:"column:status"`
		Host          string                `gorm:"column:host"`
		Port          uint32                `gorm:"column:port"`
		LastHeartbeat time.Time             `gorm:"column:last_heartbeat"`
		Updated       time.Time             `gorm:"column:updated"`
		Created       time.Time             `gorm:"column:created"`
	}
)

// TableName returns the database table name for Action.
func (Instance) TableName() string {
	return "controller_instances"
}
