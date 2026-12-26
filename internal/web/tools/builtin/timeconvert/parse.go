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

package timeconvert

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func parseInstant(value, from string, loc *time.Location) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, fmt.Errorf("value is required")
	}
	if from == "" {
		from = fromAuto
	}

	switch from {
	case fromUnix:
		return parseUnix(value, false)
	case fromUnixMS:
		return parseUnix(value, true)
	case fromRFC3339:
		return parseRFC3339(value)
	case fromDatetime:
		return parseDatetime(value, loc)
	case fromAuto:
		return parseAuto(value, loc)
	default:
		return time.Time{}, fmt.Errorf("unknown from format %q", from)
	}
}

func parseAuto(value string, loc *time.Location) (time.Time, error) {
	if digits, ok := numericDigits(value); ok {
		switch len(digits) {
		case unixSecDigits:
			return parseUnix(value, false)
		case unixMSDigits:
			return parseUnix(value, true)
		default:
			return time.Time{}, fmt.Errorf("numeric value must be 10 or 13 digits")
		}
	}
	if t, err := parseRFC3339(value); err == nil {
		return t, nil
	}
	t, err := parseDatetime(value, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("unrecognized time value")
	}
	return t, nil
}

func parseUnix(value string, millis bool) (time.Time, error) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid unix value")
	}
	if millis {
		return time.UnixMilli(n), nil
	}
	return time.Unix(n, 0), nil
}

func parseRFC3339(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid RFC3339 value")
	}
	return t, nil
}

func parseDatetime(value string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation(datetimeLayout, value, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid datetime value")
	}
	return t, nil
}

func numericDigits(value string) (string, bool) {
	s := value
	if strings.HasPrefix(s, "-") {
		s = s[1:]
	}
	if s == "" {
		return "", false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return "", false
		}
	}
	return s, true
}

func loadLocation(name string) (*time.Location, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == tzLocal {
		return time.Local, nil
	}
	if name == tzUTC {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("unknown timezone %q", name)
	}
	return loc, nil
}
