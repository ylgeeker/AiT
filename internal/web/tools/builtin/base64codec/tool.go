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

// New returns the codec.base64 tool. The caller registers it; this package does not self-register.
func New() tool.Tool {
	return codec{}
}

func (codec) Spec() tool.Spec {
	return spec()
}

func (codec) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	_ = ctx
	return convert(in)
}
