// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidServicesDescriptors indicates that services descriptors is invalid.
	ErrInvalidServicesDescriptors = errors.New(
		errors.ErrValidation,
		"invalid services descriptors",
		"INVALID_SERVICES_DESCRIPTORS",
	)

	// ErrServiceAlreadyExists indicates the supplied service is already taken.
	ErrServiceAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"service already exist",
		"SERVICE_ALREADY_EXIST",
	)
)
