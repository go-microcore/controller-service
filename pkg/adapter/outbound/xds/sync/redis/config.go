// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultBackoffInitial is the default initial backoff
	// duration for xds update subscription.
	DefaultBackoffInitial = 1 * time.Second

	// DefaultBackoffMax is the default maximum backoff
	// duration for xds update subscription.
	DefaultBackoffMax = 30 * time.Second

	// DefaultBackoffMultiplier is the default multiplier
	// for exponential backoff on xds update subscription.
	DefaultBackoffMultiplier = int64(2)
)

type (
	// Config defines xds events configuration.
	Config struct {
		Backoff *ConfigSubscribeXDSUpdateBackoff
	}

	// ConfigSubscribeXDSUpdateBackoff defines subscribe xds update backoff cache configuration.
	ConfigSubscribeXDSUpdateBackoff struct {
		Initial    time.Duration
		Max        time.Duration
		Multiplier int64
	}
)

// NewConfig creates and validates xds events configuration.
func NewConfig() *Config {
	return &Config{
		Backoff: &ConfigSubscribeXDSUpdateBackoff{
			Initial: env.DurDefault(
				"XDS_SYNC_BACKOFF_INITIAL",
				DefaultBackoffInitial,
			),
			Max: env.DurDefault(
				"XDS_SYNC_BACKOFF_MAX",
				DefaultBackoffMax,
			),
			Multiplier: env.Int64Default(
				"XDS_SYNC_BACKOFF_MULTIPLIER",
				DefaultBackoffMultiplier,
			),
		},
	}
}
