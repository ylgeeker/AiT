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

package base64codec

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/os-artificer/AiT/internal/web/tool"
)

func convert(in tool.Input) (tool.Result, error) {
	value := in[fieldValue]
	if strings.TrimSpace(value) == "" {
		return nil, fmt.Errorf("value is required")
	}

	mode := in[fieldMode]
	if mode == "" {
		mode = modeEncode
	}

	switch mode {
	case modeEncode:
		return tool.Result{outText: base64.StdEncoding.EncodeToString([]byte(value))}, nil
	case modeDecode:
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("invalid Base64")
		}
		return tool.Result{outText: string(raw)}, nil
	default:
		return nil, fmt.Errorf("unknown mode %q", mode)
	}
}
