//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"log/slog"

	xdscache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/google/wire"
	instancesrepo "go.microcore.dev/controller-service/pkg/port/outbound/instances/repository"
	"go.microcore.dev/controller-service/pkg/port/outbound/xds/projection"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		InstancesRepository instancesrepo.Repository
		Snapshot            xdscache.SnapshotCache
	}
)

func Init(opts *Options) (projection.Projection, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/xds/projection")
}

func newAdapter(
	opts *Options,
	config *Config,
	logger *slog.Logger,
) projection.Projection {
	return NewAdapter(
		&AdapterConfig{
			Config:              config,
			Logger:              logger,
			InstancesRepository: opts.InstancesRepository,
			Snapshot:            opts.Snapshot,
		},
	)
}
