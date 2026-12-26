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

// Package jsonformat implements the builtin json.format online tool.
package jsonformat

import (
	"context"

	"github.com/os-artificer/AiT/internal/web/tool"
)

// formatter is the registered json.format tool.
type formatter struct{}

// Spec returns the json.format catalog and form description.
func (formatter) Spec() tool.Spec {
	return spec()
}

// Run pretty-prints or minifies in["value"].
// ctx is unused because formatting is in-process and bounded by the request body.
// in must contain value; mode is optional and defaults to pretty.
// Returns an error when value is empty, JSON is invalid, or mode is unknown.
func (formatter) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	_ = ctx
	return formatJSON(in)
}
