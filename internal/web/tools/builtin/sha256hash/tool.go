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

// Package sha256hash implements the builtin hash.sha256 online tool.
package sha256hash

import (
	"context"

	"github.com/os-artificer/AiT/internal/web/tool"
)

// hasher is the registered hash.sha256 tool.
type hasher struct{}

// Spec returns the hash.sha256 catalog and form description.
func (hasher) Spec() tool.Spec {
	return spec()
}

// Run returns the SHA-256 hex digest of in["value"].
// ctx is unused because hashing is in-process and bounded by the request body.
// in must contain a non-empty value.
// Returns an error when value is missing or empty.
func (hasher) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	_ = ctx
	return hashText(in)
}
