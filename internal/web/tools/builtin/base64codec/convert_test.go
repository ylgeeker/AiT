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
	"context"
	"testing"

	"github.com/os-artificer/AiT/internal/web/tool"
)

func TestCodec_EncodeDecode(t *testing.T) {
	encoded, err := New().Run(context.Background(), tool.Input{fieldValue: "AiT", fieldMode: modeEncode})
	if err != nil {
		t.Fatal(err)
	}
	if encoded[outText] != "QWlU" {
		t.Fatalf("encode=%v", encoded[outText])
	}

	decoded, err := New().Run(context.Background(), tool.Input{fieldValue: "QWlU", fieldMode: modeDecode})
	if err != nil {
		t.Fatal(err)
	}
	if decoded[outText] != "AiT" {
		t.Fatalf("decode=%v", decoded[outText])
	}
}

func TestCodec_RejectsInvalidBase64(t *testing.T) {
	_, err := New().Run(context.Background(), tool.Input{fieldValue: "@@@", fieldMode: modeDecode})
	if err == nil {
		t.Fatal("expected error")
	}
}
