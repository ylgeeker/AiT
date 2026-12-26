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
	"context"
	"testing"

	"github.com/os-artificer/AiT/internal/web/tool"
)

func runConvert(t *testing.T, in tool.Input) tool.Result {
	t.Helper()
	got, err := New().Run(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// TestConvert_RejectsUnknown covers WT6.
func TestConvert_RejectsUnknown(t *testing.T) {
	_, err := New().Run(context.Background(), tool.Input{fieldValue: "not-a-time", fieldFrom: fromAuto})
	if err == nil {
		t.Fatal("expected error")
	}
}

// TestConvert_UnixRFC3339Datetime covers WT7.
func TestConvert_UnixRFC3339Datetime(t *testing.T) {
	unix := runConvert(t, tool.Input{fieldValue: "0", fieldFrom: fromUnix, fieldTimezone: tzUTC})
	if unix[outRFC3339] != "1970-01-01T00:00:00Z" || unix[outDatetime] != "1970-01-01 00:00:00" {
		t.Fatalf("unix=%v", unix)
	}

	rfc := runConvert(t, tool.Input{fieldValue: "1970-01-01T00:00:00Z", fieldFrom: fromRFC3339, fieldTimezone: tzUTC})
	if rfc[outUnix] != int64(0) {
		t.Fatalf("rfc=%v", rfc)
	}

	dt := runConvert(t, tool.Input{fieldValue: "1970-01-01 00:00:00", fieldFrom: fromDatetime, fieldTimezone: tzUTC})
	if dt[outUnix] != int64(0) {
		t.Fatalf("dt=%v", dt)
	}
}

// TestConvert_TimezoneAndNaiveDatetime covers WT8.
func TestConvert_TimezoneAndNaiveDatetime(t *testing.T) {
	got := runConvert(t, tool.Input{
		fieldValue:    "2020-01-02 03:04:05",
		fieldFrom:     fromDatetime,
		fieldTimezone: "Asia/Shanghai",
	})
	if got[outRFC3339] != "2020-01-02T03:04:05+08:00" {
		t.Fatalf("got=%v", got)
	}
	if got[outTimezone] != "Asia/Shanghai" {
		t.Fatalf("tz=%v", got[outTimezone])
	}
}

// TestConvert_AutoRejectsOtherDigitLengths covers WT8b.
func TestConvert_AutoRejectsOtherDigitLengths(t *testing.T) {
	_, err := New().Run(context.Background(), tool.Input{fieldValue: "123456789", fieldFrom: fromAuto})
	if err == nil {
		t.Fatal("expected error for 9-digit value")
	}
}

// TestConvert_RFC3339KeepsOwnOffset covers WT8c.
func TestConvert_RFC3339KeepsOwnOffset(t *testing.T) {
	got := runConvert(t, tool.Input{
		fieldValue:    "2020-01-02T03:04:05+08:00",
		fieldFrom:     fromRFC3339,
		fieldTimezone: tzUTC,
	})
	if got[outUnix] != int64(1577905445) {
		t.Fatalf("unix=%v", got[outUnix])
	}
	if got[outRFC3339] != "2020-01-01T19:04:05Z" {
		t.Fatalf("rfc=%v", got[outRFC3339])
	}
}
