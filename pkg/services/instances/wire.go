//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/controller-service/pkg/port/inbound/instances"
	actionsrepo "go.microcore.dev/controller-service/pkg/port/outbound/actions/repository"
	instancesrepo "go.microcore.dev/controller-service/pkg/port/outbound/instances/repository"
	methodsrepo "go.microcore.dev/controller-service/pkg/port/outbound/methods/repository"
	servicesrepo "go.microcore.dev/controller-service/pkg/port/outbound/services/repository"
	xdssync "go.microcore.dev/controller-service/pkg/port/outbound/xds/sync"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
)

type (
	Options struct {
		ServicesRepository  servicesrepo.Repository
		ActionsRepository   actionsrepo.Repository
		InstancesRepository instancesrepo.Repository
		MethodsRepository   methodsrepo.Repository
		XDSSync             xdssync.Sync
		MessagingManager    messaging.Manager
	}
)

func Init(opts *Options) (instances.Instances, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/instances")
}

func newService(
	opts *Options,
	config *Config,
	logger *slog.Logger,
) instances.Instances {
	return NewService(
		&ServiceConfig{
			Config:              config,
			Logger:              logger,
			ServicesRepository:  opts.ServicesRepository,
			ActionsRepository:   opts.ActionsRepository,
			InstancesRepository: opts.InstancesRepository,
			MethodsRepository:   opts.MethodsRepository,
			XDSSync:             opts.XDSSync,
			MessagingManager:    opts.MessagingManager,
		},
	)
}
