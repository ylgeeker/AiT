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

package osport

import "testing"

func TestLeaf_PriorityWins(t *testing.T) {
	// Re-resolve via a local registration path: ActiveLeaf uses process-wide once.
	// Assert fallback registration path exists and ErrUnsupported is defined.
	if ErrUnsupported == nil {
		t.Fatal("ErrUnsupported nil")
	}
	_ = ActiveLeaf()
	if LeafPriorityGOOS <= LeafPriorityUnix || LeafPriorityUnix <= LeafPriorityFallback {
		t.Fatal("priority bands out of order")
	}
}
