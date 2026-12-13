// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	// Service represents a service stored in the database.
	Service struct {
		ID                 uuid.UUID `gorm:"column:id"`
		Name               string    `gorm:"column:name"`
		Version            string    `gorm:"column:version"`
		SystemFlag         bool      `gorm:"column:system_flag"`
		PlatformFlag       bool      `gorm:"column:platform_flag"`
		ServiceDescriptors []byte    `gorm:"column:service_descriptors"`
		Updated            time.Time `gorm:"column:updated"`
		Created            time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for Service.
func (Service) TableName() string {
	return "controller_services"
}
