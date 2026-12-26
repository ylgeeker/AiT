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
	"context"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/web/tool"
)

func TestFormat_PrettyAndMinify(t *testing.T) {
	pretty, err := New().Run(context.Background(), tool.Input{fieldValue: `{"ok":true}`, fieldMode: modePretty})
	if err != nil {
		t.Fatal(err)
	}
	text, _ := pretty[outText].(string)
	if !strings.Contains(text, "\n") {
		t.Fatalf("pretty=%q", text)
	}

	minified, err := New().Run(context.Background(), tool.Input{fieldValue: "{\n  \"ok\": true\n}", fieldMode: modeMinify})
	if err != nil {
		t.Fatal(err)
	}
	if minified[outText] != `{"ok":true}` {
		t.Fatalf("minify=%v", minified[outText])
	}
}

func TestFormat_RejectsInvalidJSON(t *testing.T) {
	_, err := New().Run(context.Background(), tool.Input{fieldValue: "{", fieldMode: modePretty})
	if err == nil {
		t.Fatal("expected error")
	}
}
