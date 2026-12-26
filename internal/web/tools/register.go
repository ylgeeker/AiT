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

// Package tools registers every online tool at serve start.
package tools

import (
	"github.com/os-artificer/AiT/internal/web/tool"
	"github.com/os-artificer/AiT/internal/web/tools/builtin/base64codec"
	"github.com/os-artificer/AiT/internal/web/tools/builtin/jsonformat"
	"github.com/os-artificer/AiT/internal/web/tools/builtin/sha256hash"
	"github.com/os-artificer/AiT/internal/web/tools/builtin/timeconvert"
)

// RegisterAll adds every shipped online tool to reg.
// reg must be non-nil. Returns a duplicate-id or invalid-kind error from Registry.Register.
func RegisterAll(reg *tool.Registry) error {
	for _, item := range []tool.Tool{
		timeconvert.New(),
		jsonformat.New(),
		base64codec.New(),
		sha256hash.New(),
	} {
		if err := reg.Register(item); err != nil {
			return err
		}
	}
	return nil
}
