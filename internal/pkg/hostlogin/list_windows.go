//go:build windows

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
	"bufio"
	"context"
	"fmt"
	"strings"
	"time"
)

func platformCollect(ctx context.Context, kind string) ([]Record, error) {
	switch kind {
	case KindSession:
		return collectWindowsSessions(ctx)
	case KindLogin:
		return collectWindowsSecurity(ctx, KindLogin, "4624")
	case KindFailed:
		return collectWindowsSecurity(ctx, KindFailed, "4625")
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}

func collectWindowsSessions(ctx context.Context) ([]Record, error) {
	out, err := runCommand(ctx, "query", "user")
	if err != nil {
		// Older Windows / non-interactive: empty sessions is OK.
		return nil, nil
	}
	return parseQueryUser(out), nil
}

func parseQueryUser(text string) []Record {
	var out []Record
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(strings.ToLower(line), "username") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 1 {
			continue
		}
		user := strings.TrimPrefix(fields[0], ">")
		tty := ""
		if len(fields) > 1 {
			tty = fields[1]
		}
		out = append(out, Record{Kind: KindSession, User: user, TTY: tty})
	}
	return out
}

func collectWindowsSecurity(ctx context.Context, kind, eventID string) ([]Record, error) {
	// Best-effort textual dump; may require elevation for Security log.
	xpath := fmt.Sprintf("*[System[(EventID=%s)]]", eventID)
	out, err := runCommand(ctx, "wevtutil", "qe", "Security", "/q:"+xpath, "/c:200", "/f:text")
	if err != nil {
		return nil, fmt.Errorf("Security log EventID %s unavailable (try elevated shell): %w", eventID, err)
	}
	return parseWevtutilText(out, kind), nil
}

func parseWevtutilText(text, kind string) []Record {
	var (
		out   []Record
		cur   Record
		have  bool
		flush = func() {
			if have && cur.User != "" {
				out = append(out, cur)
			}
			cur = Record{Kind: kind}
			have = false
		}
	)
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "event["):
			flush()
			have = true
		case strings.HasPrefix(lower, "date:"):
			have = true
			raw := strings.TrimSpace(line[len("Date:"):])
			if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
				cur.Time = &t
			} else if t, err := time.Parse(time.RFC3339, raw); err == nil {
				cur.Time = &t
			}
		case strings.Contains(lower, "account name:") || strings.Contains(lower, "account name"):
			have = true
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[1])
				if name != "" && name != "-" && !strings.EqualFold(name, "system") {
					cur.User = name
				}
			}
		case strings.Contains(lower, "source network address:"):
			have = true
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				cur.Host = strings.TrimSpace(parts[1])
			}
		}
	}
	flush()
	return out
}
