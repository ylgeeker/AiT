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

package aitrun

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/pluginbin"
	"github.com/os-artificer/AiT/internal/web/outcap"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

var (
	whitelistFn = currentWhitelist
	lookupFn    = aitplugin.Lookup
	execFn      = pluginbin.ExecPath
)

// Result is captured plugin output after a whitelist run.
type Result struct {
	Stdout    string
	Stderr    string
	Truncated bool
}

// Run looks up plugin, checks the compile-time whitelist, and executes the templated argv.
// ctx bounds the child process. plugin is the manifest command name. slots fill the argv template.
// Returns a whitelist, discovery, or execution error. Stdin is an empty reader, never the process stdin.
func Run(ctx context.Context, plugin string, slots map[string]string) (Result, error) {
	if _, banned := bannedPlugins[plugin]; banned {
		return Result{}, fmt.Errorf("plugin %q is not allowed as an external web tool", plugin)
	}
	entry, ok := whitelistFn()[plugin]
	if !ok {
		return Result{}, fmt.Errorf("plugin %q is not on the aitrun whitelist", plugin)
	}

	found, discovered := lookupFn(plugin)
	if !discovered {
		return Result{}, fmt.Errorf("plugin %q is not installed", plugin)
	}

	args, err := entry.Args(slots)
	if err != nil {
		return Result{}, err
	}

	stdout := outcap.New(webconst.MaxOutputBytes)
	stderr := outcap.New(webconst.MaxOutputBytes)
	argv := append([]string{found.Manifest.Binary}, args...)
	runErr := execFn(ctx, found.Path, argv, found.Manifest.Name, emptyStdin(), stdout, stderr)
	out := Result{Stdout: stdout.String(), Stderr: stderr.String(), Truncated: stdout.Truncated || stderr.Truncated}
	if runErr != nil {
		return out, fmt.Errorf("plugin %q failed: %w: %s", plugin, runErr, out.Stderr)
	}
	return out, nil
}

func currentWhitelist() map[string]Entry {
	return productWhitelist
}

func emptyStdin() io.Reader {
	return bytes.NewReader(nil)
}
