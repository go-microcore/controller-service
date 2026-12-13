// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sync

import (
	"context"
)

type (
	// Sync defines the xds sync contract.
	Sync interface {
		SubXDSUpdate(ctx context.Context, handler XDSUpdateHandler)
		PubXDSUpdate(ctx context.Context, event XDSUpdateEvent) error
	}
)
