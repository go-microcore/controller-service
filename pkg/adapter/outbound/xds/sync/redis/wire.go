//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/controller-service/pkg/port/outbound/xds/sync"
	"go.microcore.dev/runtime/db/redis"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		RedisManager redis.Manager
	}
)

func Init(opts *Options) (sync.Sync, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/xds/sync/redis")
}

func newAdapter(
	config *Config,
	opts *Options,
	logger *slog.Logger,
) sync.Sync {
	return NewAdapter(
		&AdapterConfig{
			Config:       config,
			Logger:       logger,
			RedisManager: opts.RedisManager,
		},
	)
}
