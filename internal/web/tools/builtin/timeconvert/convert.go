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
	"time"

	"github.com/os-artificer/AiT/internal/web/tool"
)

func convert(in tool.Input) (tool.Result, error) {
	loc, err := loadLocation(in[fieldTimezone])
	if err != nil {
		return nil, err
	}

	instant, err := parseInstant(in[fieldValue], in[fieldFrom], loc)
	if err != nil {
		return nil, err
	}

	shown := instant.In(loc)
	return tool.Result{
		outUnix:     shown.Unix(),
		outUnixMS:   shown.UnixMilli(),
		outRFC3339:  shown.Format(time.RFC3339),
		outDatetime: shown.Format(datetimeLayout),
		outTimezone: loc.String(),
	}, nil
}
