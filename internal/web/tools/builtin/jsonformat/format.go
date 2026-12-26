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

package jsonformat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/os-artificer/AiT/internal/web/tool"
)

func formatJSON(in tool.Input) (tool.Result, error) {
	value := strings.TrimSpace(in[fieldValue])
	if value == "" {
		return nil, fmt.Errorf("value is required")
	}

	mode := in[fieldMode]
	if mode == "" {
		mode = modePretty
	}

	var buf bytes.Buffer
	switch mode {
	case modePretty:
		if err := json.Indent(&buf, []byte(value), "", prettyIndent); err != nil {
			return nil, fmt.Errorf("invalid JSON")
		}
	case modeMinify:
		if err := json.Compact(&buf, []byte(value)); err != nil {
			return nil, fmt.Errorf("invalid JSON")
		}
	default:
		return nil, fmt.Errorf("unknown mode %q", mode)
	}
	return tool.Result{outText: buf.String()}, nil
}
