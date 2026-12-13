// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package reconciler

import (
	"context"
)

type (
	// Reconciler defines the xds reconciler contract.
	Reconciler interface {
		// Run launches periodic projection reconciliation.
		Run(
			ctx context.Context,
			handler TaskHandler,
		)
	}
)
