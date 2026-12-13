// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidAction indicates the action is invalid.
	ErrInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)

	// ErrInvalidMethod indicates the method is invalid.
	ErrInvalidMethod = errors.New(
		errors.ErrValidation,
		"invalid method",
		"INVALID_METHOD",
	)

	// ErrMethodAlreadyExists indicates an method already exists.
	ErrMethodAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"method already exist",
		"METHOD_ALREADY_EXIST",
	)

	// ErrMethodNotFound indicates the method does not exist.
	ErrMethodNotFound = errors.New(
		errors.ErrNotFound,
		"method not found",
		"METHOD_NOT_FOUND",
	)
)
