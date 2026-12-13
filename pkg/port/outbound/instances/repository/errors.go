// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidStatus indicates the status is invalid.
	ErrInvalidStatus = errors.New(
		errors.ErrValidation,
		"invalid status",
		"INVALID_STATUS",
	)

	// ErrInvalidHost indicates the host is invalid.
	ErrInvalidHost = errors.New(
		errors.ErrValidation,
		"invalid host",
		"INVALID_HOST",
	)

	// ErrInvalidPort indicates the port is invalid.
	ErrInvalidPort = errors.New(
		errors.ErrValidation,
		"invalid port",
		"INVALID_PORT",
	)

	// ErrServiceNotFound indicates the service does not exist.
	ErrServiceNotFound = errors.New(
		errors.ErrNotFound,
		"service not found",
		"SERVICE_NOT_FOUND",
	)

	// ErrInstanceNotFound indicates the owning instance was not found.
	ErrInstanceNotFound = errors.New(
		errors.ErrNotFound,
		"instance not found",
		"INSTANCE_NOT_FOUND",
	)

	// ErrInvalidStaleTimeout indicates that the provided stale timeout value is invalid.
	ErrInvalidStaleTimeout = errors.New(
		errors.ErrValidation,
		"invalid stale timeout",
		"INVALID_STALE_TIMEOUT",
	)

	// ErrInvalidDeleteTimeout indicates that the provided delete timeout value is invalid.
	ErrInvalidDeleteTimeout = errors.New(
		errors.ErrValidation,
		"invalid delete timeout",
		"INVALID_DELETE_TIMEOUT",
	)
)
