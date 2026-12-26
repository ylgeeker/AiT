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

import "github.com/os-artificer/AiT/internal/web/tool"

const (
	toolID          = "time.convert"
	toolTitle       = "Time convert"
	toolDescription = "Convert a timestamp among Unix seconds, Unix milliseconds, RFC3339, and local datetime."
	fieldValue      = "value"
	fieldFrom       = "from"
	fieldTimezone   = "timezone"
	fromAuto        = "auto"
	fromUnix        = "unix"
	fromUnixMS      = "unix_ms"
	fromRFC3339     = "rfc3339"
	fromDatetime    = "datetime"
	tzLocal         = "Local"
	tzUTC           = "UTC"
	datetimeLayout  = "2006-01-02 15:04:05"
	unixSecDigits   = 10
	unixMSDigits    = 13
	outUnix         = "unix"
	outUnixMS       = "unix_ms"
	outRFC3339      = "rfc3339"
	outDatetime     = "datetime"
	outTimezone     = "timezone"
)

func spec() tool.Spec {
	return tool.Spec{
		ID:          toolID,
		Title:       toolTitle,
		Description: toolDescription,
		Kind:        tool.KindBuiltin,
		Fields: []tool.Field{
			{Name: fieldValue, Label: "Time value", Type: tool.FieldString, Required: true},
			{
				Name:    fieldFrom,
				Label:   "Input format",
				Type:    tool.FieldSelect,
				Default: fromAuto,
				Options: []string{fromAuto, fromUnix, fromUnixMS, fromRFC3339, fromDatetime},
			},
			{Name: fieldTimezone, Label: "Timezone", Type: tool.FieldString, Default: tzLocal},
		},
	}
}
