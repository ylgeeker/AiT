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

package syscmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"

	"github.com/os-artificer/AiT/internal/web/outcap"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

var (
	whitelistFn = currentWhitelist
	lookPathFn  = exec.LookPath
	commandFn   = exec.CommandContext
)

// Result is captured command output after a whitelist run.
type Result struct {
	Stdout    string
	Stderr    string
	Truncated bool
}

// Run looks up name on the compile-time whitelist and executes the templated argv without a shell.
// ctx bounds the child process. name is the whitelist entry name. slots fill allowed argument slots.
// Returns a whitelist, lookup, or execution error. Stdin is an empty reader, never the process stdin.
func Run(ctx context.Context, name string, slots map[string]string) (Result, error) {
	entry, ok := whitelistFn()[name]
	if !ok {
		return Result{}, fmt.Errorf("binary %q is not on the syscmd whitelist", name)
	}

	path, err := lookPathFn(entry.Binary)
	if err != nil {
		return Result{}, fmt.Errorf("binary %q not found: %w", entry.Binary, err)
	}

	args, err := entry.Args(slots)
	if err != nil {
		return Result{}, err
	}

	stdout := outcap.New(webconst.MaxOutputBytes)
	stderr := outcap.New(webconst.MaxOutputBytes)
	cmd := commandFn(ctx, path, args...)
	cmd.Stdin = emptyStdin()
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	runErr := cmd.Run()
	out := Result{Stdout: stdout.String(), Stderr: stderr.String(), Truncated: stdout.Truncated || stderr.Truncated}
	if runErr != nil {
		return out, fmt.Errorf("binary %q failed: %w: %s", name, runErr, out.Stderr)
	}
	return out, nil
}

func currentWhitelist() map[string]Entry {
	return productWhitelist
}

func emptyStdin() io.Reader {
	return bytes.NewReader(nil)
}
