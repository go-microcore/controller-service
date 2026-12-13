// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package reconciler

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultInterval is the default interval for periodic
	// xds cache synchronization.
	DefaultInterval = 5 * time.Minute
)

type (
	// Config defines xds events configuration.
	Config struct {
		Interval time.Duration
	}
)

// NewConfig creates and validates xds events configuration.
func NewConfig() *Config {
	return &Config{
		Interval: env.DurDefault(
			"XDS_RECONCILER_INTERVAL",
			DefaultInterval,
		),
	}
}
