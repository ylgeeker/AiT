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

// Package timeconvert implements the builtin time.convert online tool.
package timeconvert

import (
	"context"
	_ "time/tzdata"

	"github.com/os-artificer/AiT/internal/web/tool"
)

// converter is the registered time.convert tool.
type converter struct{}

// Spec returns the time.convert catalog and form description.
func (converter) Spec() tool.Spec {
	return spec()
}

// Run converts in["value"] among Unix seconds, Unix milliseconds, RFC3339, and datetime.
// ctx is unused because conversion is in-process and bounded by the request body.
// in must contain value; from and timezone are optional.
// Returns a conversion error when value is empty or unrecognized, from is unknown, or timezone cannot be loaded.
func (converter) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	_ = ctx
	return convert(in)
}
