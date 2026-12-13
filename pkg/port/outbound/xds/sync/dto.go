// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sync

import (
	"context"
)

type (
	// XDSUpdateHandler processes a xds update notification.
	XDSUpdateHandler func(ctx context.Context) error

	// XDSUpdateEvent identifies xds change kind.
	XDSUpdateEvent string
)

const (
	// Register indicates a instance was registered.
	Register XDSUpdateEvent = "register"

	// Cleanup indicates a instance was deleted.
	Cleanup XDSUpdateEvent = "cleanup"

	// Heartbeat indicates a instance was reactivated.
	Heartbeat XDSUpdateEvent = "heartbeat"
)
