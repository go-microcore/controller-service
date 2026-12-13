// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// Processor.

	// DefaultCleanupInstancesTimeoutStale is the initial timeout for cleanup instances stale.
	DefaultCleanupInstancesTimeoutStale = 30 * time.Second

	// DefaultCleanupInstancesTimeoutDelete is the initial timeout for cleanup instances delete.
	DefaultCleanupInstancesTimeoutDelete = 60 * time.Second

	// DefaultCleanupInstancesBackoffInitial is the initial backoff duration for the cleanup instances.
	DefaultCleanupInstancesBackoffInitial = 2 * time.Second

	// DefaultCleanupInstancesBackoffErrorMax is the maximum backoff duration after cleanup instances errors.
	DefaultCleanupInstancesBackoffErrorMax = 30 * time.Second

	// DefaultCleanupInstancesBackoffErrorMultiplier is the multiplier for cleanup instances error backoff.
	DefaultCleanupInstancesBackoffErrorMultiplier = int64(2)
)

type (
	// Config defines the worker configuration.
	Config struct {
		Cleanup *ConfigCleanup
	}

	// ConfigCleanup defines config cleanup.
	ConfigCleanup struct {
		Timeout *ConfigTimeout
		Backoff *ConfigBackoff
	}

	// ConfigTimeout defines timeouts settings.
	ConfigTimeout struct {
		Stale  time.Duration
		Delete time.Duration
	}

	// ConfigBackoff defines backoff settings.
	ConfigBackoff struct {
		Initial time.Duration
		Error   *ConfigBackoffError
	}

	// ConfigBackoffError defines error backoff settings.
	ConfigBackoffError struct {
		Max        time.Duration
		Multiplier int64
	}
)

// NewConfig returns the default worker configuration.
func NewConfig() *Config {
	return &Config{
		Cleanup: &ConfigCleanup{
			Timeout: &ConfigTimeout{
				Stale: env.DurDefault(
					"CLEANUP_INSTANCES_TIMEOUT_STALE",
					DefaultCleanupInstancesTimeoutStale,
				),
				Delete: env.DurDefault(
					"CLEANUP_INSTANCES_TIMEOUT_DELETE",
					DefaultCleanupInstancesTimeoutDelete,
				),
			},
			Backoff: &ConfigBackoff{
				Initial: env.DurDefault(
					"CLEANUP_INSTANCES_BACKOFF_INITIAL",
					DefaultCleanupInstancesBackoffInitial,
				),
				Error: &ConfigBackoffError{
					Max: env.DurDefault(
						"CLEANUP_INSTANCES_BACKOFF_ERROR_MAX",
						DefaultCleanupInstancesBackoffErrorMax,
					),
					Multiplier: env.Int64Default(
						"CLEANUP_INSTANCES_BACKOFF_ERROR_MULTIPLIER",
						DefaultCleanupInstancesBackoffErrorMultiplier,
					),
				},
			},
		},
	}
}
