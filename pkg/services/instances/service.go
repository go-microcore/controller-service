// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	openapi "github.com/google/gnostic-models/openapiv3"
	"github.com/google/uuid"
	controllercommonv1 "go.microcore.dev/controller-contract/gen/microcore/controller/common/v1"
	"go.microcore.dev/controller-service/pkg/domain"
	"go.microcore.dev/controller-service/pkg/port/inbound/instances"
	actionsrepo "go.microcore.dev/controller-service/pkg/port/outbound/actions/repository"
	instancesrepo "go.microcore.dev/controller-service/pkg/port/outbound/instances/repository"
	methodsrepo "go.microcore.dev/controller-service/pkg/port/outbound/methods/repository"
	servicesrepo "go.microcore.dev/controller-service/pkg/port/outbound/services/repository"
	xdssync "go.microcore.dev/controller-service/pkg/port/outbound/xds/sync"
	"go.microcore.dev/runtime/messaging"
	"google.golang.org/protobuf/proto"
)

type (
	// ServiceConfig provides services service configuration.
	ServiceConfig struct {
		Config              *Config
		Logger              *slog.Logger
		ServicesRepository  servicesrepo.Repository
		ActionsRepository   actionsrepo.Repository
		InstancesRepository instancesrepo.Repository
		MethodsRepository   methodsrepo.Repository
		XDSSync             xdssync.Sync
		MessagingManager    messaging.Manager
	}

	service struct {
		config              *Config
		logger              *slog.Logger
		servicesRepository  servicesrepo.Repository
		actionsRepository   actionsrepo.Repository
		instancesRepository instancesrepo.Repository
		methodsRepository   methodsrepo.Repository
		xdsSync             xdssync.Sync
		messagingManager    messaging.Manager
	}

	backoffData struct {
		currentState string
		newState     string
		backoff      time.Duration
		initial      time.Duration
		maximum      time.Duration
		mul          int64
	}
)

const (
	backoffJitter = 0.2

	stateActive = "active"
	stateError  = "error"

	syncChannel = "controller:sync"
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) instances.Instances {
	return &service{
		config:              config.Config,
		logger:              config.Logger,
		servicesRepository:  config.ServicesRepository,
		actionsRepository:   config.ActionsRepository,
		instancesRepository: config.InstancesRepository,
		methodsRepository:   config.MethodsRepository,
		xdsSync:             config.XDSSync,
		messagingManager:    config.MessagingManager,
	}
}

// Register register a new instance.
func (s *service) Register(
	ctx context.Context,
	data instances.RegisterData,
) (*domain.Instance, error) {
	// Validate service descriptors
	if data.ServiceDescriptors == nil {
		return nil, instances.ErrInvalidServicesDescriptors
	}

	var serviceID uuid.UUID

	// Search service
	if services, err := s.servicesRepository.Search(
		ctx,
		servicesrepo.SearchData{
			Name: []string{data.Name},
		},
	); err != nil {
		return nil, fmt.Errorf("search service: %w", err)
	} else if len(services) == 0 {
		// Marshal services descriptors
		servicesDescriptors, err := proto.Marshal(data.ServiceDescriptors)
		if err != nil {
			return nil, fmt.Errorf("marshal service descriptors: %w", err)
		}

		// Create service
		service, err := s.servicesRepository.Create(
			ctx,
			servicesrepo.CreateData{
				Name:               data.Name,
				Version:            data.Version,
				SystemFlag:         data.SystemFlag,
				PlatformFlag:       data.PlatformFlag,
				ServiceDescriptors: servicesDescriptors,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("create service: %w", err)
		}

		serviceID = service.ID

		type Action struct {
			Namespace string
			Resource  string
			Action    string
			Summary   string
			Method    string
		}

		var actions []Action

		for _, file := range data.ServiceDescriptors.GetFile() {
			for _, service := range file.GetService() {
				serviceName := service.GetName()
				serviceOptions := service.GetOptions()

				if serviceOptions == nil ||
					!proto.HasExtension(
						serviceOptions,
						controllercommonv1.E_Namespace,
					) {
					continue
				}

				namespace, ok := proto.GetExtension(
					serviceOptions,
					controllercommonv1.E_Namespace,
				).(string)
				if !ok || namespace == "" {
					continue
				}

				for _, method := range service.GetMethod() {
					fullMethod := fmt.Sprintf(
						"/%s.%s/%s",
						file.GetPackage(),
						serviceName,
						method.GetName(),
					)

					methodOptions := method.GetOptions()

					if methodOptions == nil ||
						!proto.HasExtension(
							methodOptions,
							controllercommonv1.E_Resource,
						) ||
						!proto.HasExtension(
							methodOptions,
							controllercommonv1.E_Action,
						) {
						continue
					}

					resource, resourceOK := proto.GetExtension(
						methodOptions,
						controllercommonv1.E_Resource,
					).(string)

					action, actionOK := proto.GetExtension(
						methodOptions,
						controllercommonv1.E_Action,
					).(string)

					if !resourceOK || !actionOK ||
						resource == "" || action == "" {
						continue
					}

					var summary string

					if proto.HasExtension(
						methodOptions,
						openapi.E_Operation,
					) {
						operation, operationOK := proto.GetExtension(
							methodOptions,
							openapi.E_Operation,
						).(*openapi.Operation)

						if operationOK {
							summary = operation.GetSummary()
						}
					}

					actions = append(actions, Action{
						Namespace: namespace,
						Resource:  resource,
						Action:    action,
						Summary:   summary,
						Method:    fullMethod,
					})
				}
			}
		}

		// Create actions
		for _, item := range actions {
			action, err := s.actionsRepository.Create(
				ctx,
				actionsrepo.CreateData{
					ServiceID: serviceID,
					Namespace: item.Namespace,
					Resource:  item.Resource,
					Action:    item.Action,
					Summary:   item.Summary,
				},
			)
			if err != nil {
				return nil, fmt.Errorf("create action: %w", err)
			}

			// Create method
			if _, err := s.methodsRepository.Create(
				ctx,
				methodsrepo.CreateData{
					ActionID: action.ID,
					Method:   item.Method,
				},
			); err != nil {
				return nil, fmt.Errorf("create method: %w", err)
			}
		}

		// Sync methods
		s.syncMethods(ctx, "register")
	} else {
		if data.Version != services[0].Version {
			return nil, instances.ErrServiceAlreadyExists
		}

		serviceID = services[0].ID
	}

	// Create instance
	instance, err := s.instancesRepository.Create(
		ctx,
		instancesrepo.CreateData{
			ServiceID:     serviceID,
			Status:        domain.InstanceStatusActive,
			Host:          data.Host,
			Port:          data.Port,
			LastHeartbeat: time.Now(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create instance: %w", err)
	}

	// Sync xDS
	s.syncXDS(ctx, xdssync.Register)

	return instance, nil
}

// Search returns instances matching the provided filters.
func (s *service) Search(
	ctx context.Context,
	data instances.SearchData,
) (*instances.SearchResult, error) {
	// Search instances
	items, err := s.instancesRepository.Search(
		ctx,
		instancesrepo.SearchData{
			ID:        data.ID,
			ServiceID: data.ServiceID,
			Status:    data.Status,
			Host:      data.Host,
			Port:      data.Port,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make result
	res := &instances.SearchResult{
		Instances: items,
	}

	return res, nil
}

// Heartbeat updates the instance's last heartbeat timestamp and sets its status to active.
func (s *service) Heartbeat(
	ctx context.Context,
	id uuid.UUID,
) error {
	// Get instance
	instance, err := s.instancesRepository.Get(
		ctx,
		id,
	)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}

	// Update instance
	if err := s.instancesRepository.Update(
		ctx,
		id,
		instancesrepo.UpdateData{
			Status:        new(domain.InstanceStatusActive),
			LastHeartbeat: new(time.Now()),
		},
	); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	// Sync xDS
	if instance.Status == domain.InstanceStatusStale {
		s.syncXDS(ctx, xdssync.Heartbeat)
	}

	return nil
}

func (s *service) CleanupWorker(
	ctx context.Context,
) {
	// Set initial state
	state := stateActive
	backoff := s.config.Cleanup.Backoff.Initial

	s.logger.InfoContext(
		ctx,
		"started",
		slog.String("worker", "cleanup"),
		slog.Group(
			"timeout",
			slog.Duration("stale", s.config.Cleanup.Timeout.Stale),
			slog.Duration("delete", s.config.Cleanup.Timeout.Delete),
		),
		slog.Group(
			"backoff",
			slog.Duration("initial", s.config.Cleanup.Backoff.Initial),
			slog.Group(
				"error",
				slog.Duration("max", s.config.Cleanup.Backoff.Error.Max),
				slog.Int64("multiplier", s.config.Cleanup.Backoff.Error.Multiplier),
			),
		),
	)

	for {
		// Shutdown handle
		if ctx.Err() != nil {
			s.termLog(ctx, "cleanup")
			return
		}

		res, err := s.instancesRepository.Cleanup(
			ctx,
			instancesrepo.CleanupData{
				StaleTimeout:  s.config.Cleanup.Timeout.Stale,
				DeleteTimeout: s.config.Cleanup.Timeout.Delete,
			},
		)

		switch {
		case err != nil:
			state, backoff = s.incBackoff(
				backoffData{
					currentState: state,
					newState:     stateError,
					backoff:      backoff,
					initial:      s.config.Cleanup.Backoff.Initial,
					maximum:      s.config.Cleanup.Backoff.Error.Max,
					mul:          s.config.Cleanup.Backoff.Error.Multiplier,
				},
			)

			s.logger.ErrorContext(
				ctx,
				"error",
				slog.String("worker", "cleanup"),
				slog.Any("error", err),
			)

		default:
			state = stateActive
			backoff = s.config.Cleanup.Backoff.Initial

			if res.StaleCount > 0 || res.DeletedInstanceCount > 0 || res.DeletedServiceCount > 0 {
				s.syncXDS(ctx, xdssync.Cleanup)
			}

			if res.DeletedServiceCount > 0 {
				s.syncMethods(ctx, "cleanup")
			}

			s.logger.DebugContext(
				ctx,
				"success",
				slog.String("worker", "cleanup"),
				slog.Group(
					"count",
					slog.Int64("stale", res.StaleCount),
					slog.Int64("deleted_instance", res.DeletedInstanceCount),
					slog.Int64("deleted_service", res.DeletedServiceCount),
				),
			)
		}

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			s.termLog(ctx, "cleanup")
			return
		}
	}
}

// incBackoff calculates the next polling backoff duration for the worker.
//
// The backoff strategy is state-aware:
//
//   - If the worker transitions into a new state (for example,
//     ACTIVE → IDLE or ERROR → IDLE), the backoff is reset to
//     the configured initial value.
//
//   - If the worker remains in the same state, the backoff grows
//     exponentially using the provided multiplier and is capped
//     by maxBackoff.
//
//   - The resulting value is clamped to at least the configured
//     initial backoff to prevent zero or invalid durations.
//
//   - A bounded random jitter is applied to the final duration
//     to avoid synchronized polling bursts across multiple worker
//     instances (thundering herd problem).
//
// Returns the updated worker state and the next backoff duration.
func (s *service) incBackoff(
	data backoffData,
) (string, time.Duration) {
	if data.currentState != data.newState {
		data.backoff = data.initial
	}

	next := time.Duration(
		max(
			int64(data.initial),
			min(
				int64(data.backoff)*data.mul,
				int64(data.maximum),
			),
		),
	)

	delta := int64(float64(next) * backoffJitter)

	if delta <= 0 {
		return data.newState, next
	}

	// Random value in [-delta, +delta]
	offset := rand.Int64N(delta*2+1) - delta //nolint:gosec // jitter does not require cryptographic randomness

	return data.newState, next + time.Duration(offset)
}

func (s *service) termLog(
	ctx context.Context,
	name string,
) {
	s.logger.InfoContext(
		ctx,
		"terminated",
		slog.String("worker", name),
	)
}

func (s *service) syncMethods(
	ctx context.Context,
	event string,
) {
	if s.messagingManager == nil {
		return
	}

	if err := s.messagingManager.Publish(
		ctx,
		syncChannel,
		messaging.Message{
			Descriptor: messaging.Descriptor{
				Namespace: "Interceptor",
				Resource:  "Methods",
				Action:    "Sync",
			},
			Headers: messaging.Headers{},
			Body:    nil,
		},
	); err != nil {
		s.logger.ErrorContext(
			ctx,
			"sync methods",
			slog.Any("error", err),
			slog.String("event", event),
		)
	}
}

func (s *service) syncXDS(
	ctx context.Context,
	event xdssync.XDSUpdateEvent,
) {
	if s.xdsSync == nil {
		return
	}

	if err := s.xdsSync.PubXDSUpdate(ctx, event); err != nil {
		s.logger.ErrorContext(
			ctx,
			"sync xds",
			slog.Any("error", err),
			slog.Any("event", event),
		)
	}
}
