//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package services

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/controller-service/pkg/port/inbound/services"
	"go.microcore.dev/controller-service/pkg/port/outbound/services/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		Repository repository.Repository
	}
)

func Init(opts *Options) (services.Services, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/services")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) services.Services {
	return NewService(
		&ServiceConfig{
			Logger:     logger,
			Repository: opts.Repository,
		},
	)
}
