//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package reconciler

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/controller-service/pkg/port/outbound/xds/reconciler"
	"go.microcore.dev/runtime/log"
)

func Init() (reconciler.Reconciler, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/xds/reconciler")
}

func newAdapter(
	config *Config,
	logger *slog.Logger,
) reconciler.Reconciler {
	return NewAdapter(
		&AdapterConfig{
			Config: config,
			Logger: logger,
		},
	)
}
