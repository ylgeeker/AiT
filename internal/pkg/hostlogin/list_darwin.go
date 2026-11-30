//go:build darwin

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

package hostlogin

import (
	"context"
	"fmt"
)

func platformCollect(ctx context.Context, kind string) ([]Record, error) {
	switch kind {
	case KindSession:
		out, err := runCommand(ctx, "who")
		if err != nil {
			return nil, err
		}
		return parseWhoLines(out, KindSession), nil
	case KindLogin:
		out, err := runCommand(ctx, "last", "-n", "5000")
		if err != nil {
			return nil, err
		}
		return parseLastLines(out, KindLogin), nil
	case KindFailed:
		out, err := runCommand(ctx, "lastb", "-n", "5000")
		if err != nil {
			return nil, fmt.Errorf("failed logins unavailable on this Mac (no lastb/btmp): %w", err)
		}
		return parseLastLines(out, KindFailed), nil
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}
