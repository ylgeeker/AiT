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

package sha256hash

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/os-artificer/AiT/internal/web/tool"
)

func TestHash_SHA256(t *testing.T) {
	got, err := New().Run(context.Background(), tool.Input{fieldValue: "AiT"})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("AiT"))
	want := hex.EncodeToString(sum[:])
	if got[outHex] != want {
		t.Fatalf("hex=%v want %s", got[outHex], want)
	}
}

func TestHash_RejectsEmpty(t *testing.T) {
	_, err := New().Run(context.Background(), tool.Input{})
	if err == nil {
		t.Fatal("expected error")
	}
}
