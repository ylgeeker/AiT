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

// Package base64codec implements the builtin codec.base64 online tool.
package base64codec

import (
	"context"

	"github.com/os-artificer/AiT/internal/web/tool"
)

// codec is the registered codec.base64 tool.
type codec struct{}

// Spec returns the codec.base64 catalog and form description.
func (codec) Spec() tool.Spec {
	return spec()
}

// Run encodes or decodes in["value"] with standard Base64.
// ctx is unused because conversion is in-process and bounded by the request body.
// in must contain value; mode is optional and defaults to encode.
// Returns an error when value is empty, decode input is invalid, or mode is unknown.
func (codec) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	_ = ctx
	return convert(in)
}
