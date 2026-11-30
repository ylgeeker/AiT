//go:build linux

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
		return collectLinuxSession(ctx)
	case KindLogin:
		return collectLinuxLogin(ctx)
	case KindFailed:
		return collectLinuxFailed(ctx)
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}

func collectLinuxSession(ctx context.Context) ([]Record, error) {
	if recs, err := parseUtmpFile(linuxUtmpPath, KindSession, false); err == nil {
		return recs, nil
	}
	out, err := runCommand(ctx, "who")
	if err != nil {
		return nil, err
	}
	return parseWhoLines(out, KindSession), nil
}

func collectLinuxLogin(ctx context.Context) ([]Record, error) {
	if recs, err := parseUtmpFile(linuxWtmpPath, KindLogin, false); err == nil {
		return recs, nil
	}
	out, err := runCommand(ctx, "last", "-F", "-n", "5000")
	if err != nil {
		out, err = runCommand(ctx, "last", "-n", "5000")
		if err != nil {
			return nil, err
		}
	}
	return parseLastLines(out, KindLogin), nil
}

func collectLinuxFailed(ctx context.Context) ([]Record, error) {
	if recs, err := parseUtmpFile(linuxBtmpPath, KindFailed, false); err == nil {
		return recs, nil
	}
	out, err := runCommand(ctx, "lastb", "-F", "-n", "5000")
	if err != nil {
		out, err = runCommand(ctx, "lastb", "-n", "5000")
		if err != nil {
			return nil, fmt.Errorf("btmp/lastb unavailable (try sudo): %w", err)
		}
	}
	return parseLastLines(out, KindFailed), nil
}
