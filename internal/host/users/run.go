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

package users

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/os-artificer/AiT/internal/pkg/errhint"
	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
	"github.com/os-artificer/AiT/internal/pkg/logsrc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

func run(ctx context.Context, stdout, stderr io.Writer, f flags) error {
	q, err := buildQuery(f, time.Now())
	if err != nil {
		return err
	}

	res, err := hostlogin.List(ctx, q)
	if err != nil {
		if errors.Is(err, hostlogin.ErrAllSourcesFailed) {
			return errhint.WithTry(err,
				"Could not read login sources (permission or missing logs).",
				toolname.HostCLI("users --kind session"),
				"sudo "+toolname.HostCLI("users --kind failed"),
			)
		}
		if errors.Is(err, hostlogin.ErrInvalidKind) {
			return invalidKindErr(f.Kind)
		}
		return err
	}

	for _, n := range res.Notices {
		fmt.Fprintf(stderr, "notice: %s\n", n)
	}

	now := time.Now()
	if f.JSON {
		return hostlogin.WriteRecordsJSON(stdout, now, res.Records)
	}
	_, err = io.WriteString(stdout, hostlogin.FormatTable(res.Records))
	return err
}

func buildQuery(f flags, now time.Time) (hostlogin.Query, error) {
	q := hostlogin.Query{
		Kind:  f.Kind,
		User:  f.User,
		Limit: f.Limit,
	}
	if f.Since != "" {
		t, err := logsrc.ParseTimeExpression(f.Since, now)
		if err != nil {
			return hostlogin.Query{}, errhint.WithTry(err, "Could not parse --since.",
				toolname.HostCLI("users --since 24h"),
				toolname.HostCLI("users --since today"),
			)
		}
		q.Since = &t
	}
	if f.Until != "" {
		t, err := logsrc.ParseTimeExpression(f.Until, now)
		if err != nil {
			return hostlogin.Query{}, errhint.WithTry(err, "Could not parse --until.",
				toolname.HostCLI("users --until now"),
				toolname.HostCLI("users --since 24h --until 1h"),
			)
		}
		q.Until = &t
	}

	nq, err := hostlogin.NormalizeQuery(q)
	if err != nil {
		if errors.Is(err, hostlogin.ErrInvalidKind) {
			return hostlogin.Query{}, invalidKindErr(f.Kind)
		}
		return hostlogin.Query{}, err
	}
	return nq, nil
}

func invalidKindErr(kind string) error {
	return errhint.WithTry(
		fmt.Errorf("%w: %q", hostlogin.ErrInvalidKind, kind),
		"Use --kind all, session, login, or failed.",
		toolname.HostCLI("users --kind session"),
		toolname.HostCLI("users --kind failed --limit 20"),
	)
}
