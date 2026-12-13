// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"github.com/google/uuid"
	actions "go.microcore.dev/controller-service/pkg/adapter/outbound/actions/repository/postgres/model"
)

type (
	// Method represents a action stored in the database.
	Method struct {
		ActionID uuid.UUID       `gorm:"column:action_id"`
		Action   *actions.Action `gorm:"foreignKey:ID;references:ActionID"`
		Method   string          `gorm:"column:method"`
		Updated  time.Time       `gorm:"column:updated"`
		Created  time.Time       `gorm:"column:created"`
	}
)

// TableName returns the database table name for Method.
func (Method) TableName() string {
	return "controller_methods"
}
