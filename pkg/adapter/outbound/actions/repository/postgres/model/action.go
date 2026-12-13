// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"github.com/google/uuid"
	services "go.microcore.dev/controller-service/pkg/adapter/outbound/services/repository/postgres/model"
)

type (
	// Action represents a action stored in the database.
	Action struct {
		ID        uuid.UUID        `gorm:"column:id"`
		ServiceID uuid.UUID        `gorm:"column:service_id"`
		Service   services.Service `gorm:"foreignKey:ID;references:ServiceID"`
		Namespace string           `gorm:"column:namespace"`
		Resource  string           `gorm:"column:resource"`
		Action    string           `gorm:"column:action"`
		Summary   string           `gorm:"column:summary"`
		Updated   time.Time        `gorm:"column:updated"`
		Created   time.Time        `gorm:"column:created"`
	}
)

// TableName returns the database table name for Action.
func (Action) TableName() string {
	return "controller_actions"
}
