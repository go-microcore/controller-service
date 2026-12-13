// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"

	"github.com/google/uuid"
)

type (
	// Service represents a registered Microcore service and its contract version.
	Service struct {
		ID                 uuid.UUID
		Name               string
		Version            string
		SystemFlag         bool
		PlatformFlag       bool
		ServiceDescriptors []byte
		Updated            time.Time
		Created            time.Time
	}
)
