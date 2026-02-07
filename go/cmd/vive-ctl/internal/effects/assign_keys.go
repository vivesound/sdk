// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"vivesound.com/sdk/go/vsapi"
)

// AssignKeys assigns a minimum unused key (starting from 1) to each
// effect in the chain that does not already have an explicit key.
func AssignKeys(chain []vsapi.EffectConfig) {
	usedKeys := make(map[uint32]bool)

	for _, ec := range chain {
		if ec.EffectKey != 0 {
			usedKeys[ec.EffectKey] = true
		}
	}

	for i := range chain {
		if chain[i].EffectKey == 0 {
			k := uint32(1)
			for usedKeys[k] {
				k++
			}
			chain[i].EffectKey = k
			usedKeys[k] = true
		}
	}
}
