/**
 * Copyright 2026 AiT authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
**/

// Package aitrun executes discovered AiT plugins from a compile-time whitelist.
package aitrun

import "github.com/os-artificer/AiT/internal/pkg/toolname"

var bannedPlugins = map[string]struct{}{
	toolname.SSH:     {},
	toolname.AITSSH:  {},
	toolname.Agent:   {},
	toolname.Keep:    {},
	toolname.AITKeep: {},
	toolname.Web:     {},
	toolname.AITWeb:  {},
}

// productWhitelist is empty in v1. Later external AiT tools add entries here.
var productWhitelist = map[string]Entry{}

// Entry is one allowed plugin and its argv template builder.
type Entry struct {
	Plugin string
	Args   func(slots map[string]string) ([]string, error)
}
