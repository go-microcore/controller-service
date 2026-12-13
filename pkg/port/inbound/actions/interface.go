// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package actions

import (
	"context"
)

type (
	// Actions defines the actions service contract.
	Actions interface {
		Search(
			ctx context.Context,
			data SearchData,
		) (*SearchResult, error)
	}
)
