// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrServiceAlreadyExists indicates the supplied service is already taken.
	ErrServiceAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"service already exist",
		"SERVICE_ALREADY_EXIST",
	)

	// ErrInvalidName indicates the name format is invalid.
	ErrInvalidName = errors.New(
		errors.ErrValidation,
		"invalid name",
		"INVALID_NAME",
	)

	// ErrInvalidVersion indicates the version format is invalid.
	ErrInvalidVersion = errors.New(
		errors.ErrValidation,
		"invalid version",
		"INVALID_VERSION",
	)

	// ErrInvalidServicesDescriptors indicates the services descriptors format is invalid.
	ErrInvalidServicesDescriptors = errors.New(
		errors.ErrValidation,
		"invalid services descriptors",
		"INVALID_SERVICES_RESCRIPTORS",
	)

	// ErrServiceNotFound indicates the requested service does not exist.
	ErrServiceNotFound = errors.New(
		errors.ErrNotFound,
		"service not found",
		"SERVICE_NOT_FOUND",
	)
)
