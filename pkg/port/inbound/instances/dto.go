// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"github.com/google/uuid"
	"go.microcore.dev/controller-service/pkg/domain"
	"google.golang.org/protobuf/types/descriptorpb"
)

type (
	// RegisterData contains the fields required to register an service.
	RegisterData struct {
		Name               string
		Version            string
		ServiceDescriptors *descriptorpb.FileDescriptorSet
		Host               string
		Port               uint32
		SystemFlag         bool
		PlatformFlag       bool
	}

	// SearchData contains the filters used to find services.
	SearchData struct {
		ID        []uuid.UUID
		ServiceID []uuid.UUID
		Status    []domain.InstanceStatus
		Host      []string
		Port      []uint32
	}

	// SearchResult contains the services returned by a search query.
	SearchResult struct {
		Instances []domain.Instance
	}
)
