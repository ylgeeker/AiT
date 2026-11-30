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

import "errors"

var (
	// ErrInvalidKind is returned when Query.Kind is not a known value.
	ErrInvalidKind = errors.New("invalid users kind")
	// ErrInvalidLimit is returned when Query.Limit is negative.
	ErrInvalidLimit = errors.New("invalid users limit")
	// ErrAllSourcesFailed means every requested kind failed and no rows remain.
	ErrAllSourcesFailed = errors.New("login sources unavailable")
)
