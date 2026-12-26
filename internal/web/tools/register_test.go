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

package tools

import (
	"testing"

	"github.com/os-artificer/AiT/internal/web/tool"
)

// TestRegisterAll_BuiltinOnly covers WT3 catalog membership and WT10 registration without route changes.
func TestRegisterAll_BuiltinOnly(t *testing.T) {
	reg := tool.NewRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatal(err)
	}
	list := reg.List()
	want := []string{"codec.base64", "hash.sha256", "json.format", "time.convert"}
	if len(list) != len(want) {
		t.Fatalf("list=%v", list)
	}
	for i, spec := range list {
		if spec.ID != want[i] || spec.Kind != tool.KindBuiltin {
			t.Fatalf("list=%v", list)
		}
	}
}
