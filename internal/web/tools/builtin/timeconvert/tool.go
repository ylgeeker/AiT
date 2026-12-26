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

// New returns the time.convert tool. The caller registers it; this package does not self-register.
func New() tool.Tool {
	return converter{}
}

func (converter) Spec() tool.Spec {
	return spec()
}

func (converter) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	_ = ctx
	return convert(in)
}
