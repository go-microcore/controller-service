// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// Method represents a registered resource method exposed by a action.
	Method struct {
		Action  Action
		Method  string
		Updated time.Time
		Created time.Time
	}
)
