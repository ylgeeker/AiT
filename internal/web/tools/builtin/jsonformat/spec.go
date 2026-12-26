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

import "github.com/os-artificer/AiT/internal/web/tool"

const (
	toolID          = "json.format"
	toolTitle       = "JSON format"
	toolDescription = "Pretty-print or minify a JSON document."
	fieldValue      = "value"
	fieldMode       = "mode"
	modePretty      = "pretty"
	modeMinify      = "minify"
	outText         = "text"
	prettyIndent    = "  "
)

func spec() tool.Spec {
	return tool.Spec{
		ID:          toolID,
		Title:       toolTitle,
		Description: toolDescription,
		Kind:        tool.KindBuiltin,
		Fields: []tool.Field{
			{Name: fieldValue, Label: "JSON text", Type: tool.FieldTextarea, Required: true},
			{
				Name:    fieldMode,
				Label:   "Mode",
				Type:    tool.FieldSelect,
				Default: modePretty,
				Options: []string{modePretty, modeMinify},
			},
		},
	}
}
