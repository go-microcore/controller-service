// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidNamespace indicates the namespace is invalid.
	ErrInvalidNamespace = errors.New(
		errors.ErrValidation,
		"invalid namespace",
		"INVALID_NAMESPACE",
	)

	// ErrInvalidResource indicates the resource is invalid.
	ErrInvalidResource = errors.New(
		errors.ErrValidation,
		"invalid resource",
		"INVALID_RESOURCE",
	)

	// ErrInvalidAction indicates the action is invalid.
	ErrInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)

	// ErrActionAlreadyExists indicates an action already exists.
	ErrActionAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"action already exist",
		"ACTION_ALREADY_EXIST",
	)

	// ErrServiceNotFound indicates the service does not exist.
	ErrServiceNotFound = errors.New(
		errors.ErrNotFound,
		"service not found",
		"SERVICE_NOT_FOUND",
	)

	// ErrActionNotFound indicates the owning action was not found.
	ErrActionNotFound = errors.New(
		errors.ErrNotFound,
		"action not found",
		"ACTION_NOT_FOUND",
	)
)
