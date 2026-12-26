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
	"context"
	"io"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

func TestRun_ProductWhitelistEmpty(t *testing.T) {
	ResetForTest()
	_, err := Run(context.Background(), "img", nil)
	if err == nil || !strings.Contains(err.Error(), "whitelist") {
		t.Fatalf("err=%v", err)
	}
}

// TestRun_RejectsUnknownOrMissing covers WT5b.
func TestRun_RejectsUnknownOrMissing(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetWhitelistForTest(map[string]Entry{
		"img": {Plugin: "img", Args: func(map[string]string) ([]string, error) { return []string{"--json"}, nil }},
	})
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) { return aitplugin.Plugin{}, false })
	_, err := Run(context.Background(), "img", nil)
	if err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("err=%v", err)
	}
}

// TestRun_EmptyStdin covers WT5d for aitrun.
func TestRun_EmptyStdin(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetWhitelistForTest(map[string]Entry{
		"img": {Plugin: "img", Args: func(map[string]string) ([]string, error) { return nil, nil }},
	})
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{Path: "/unused", Manifest: aitplugin.Manifest{Name: "img", Binary: "aitimg"}}, true
	})
	var gotStdin string
	var stdinNil bool
	SetExecForTest(func(_ context.Context, _ string, _ []string, pluginCMD string, in io.Reader, out, _ io.Writer) error {
		if pluginCMD != "img" {
			t.Fatalf("pluginCMD=%q", pluginCMD)
		}
		if in == nil {
			stdinNil = true
			return nil
		}
		b, _ := io.ReadAll(in)
		gotStdin = string(b)
		_, _ = io.WriteString(out, "ok")
		return nil
	})
	got, err := Run(context.Background(), "img", nil)
	if err != nil {
		t.Fatal(err)
	}
	if stdinNil || gotStdin != "" {
		t.Fatalf("stdinNil=%v stdin=%q", stdinNil, gotStdin)
	}
	if got.Stdout != "ok" {
		t.Fatalf("stdout=%q", got.Stdout)
	}
}

// TestRun_TruncatesOutput covers WT5e for aitrun.
func TestRun_TruncatesOutput(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetWhitelistForTest(map[string]Entry{
		"img": {Plugin: "img", Args: func(map[string]string) ([]string, error) { return nil, nil }},
	})
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{Path: "/unused", Manifest: aitplugin.Manifest{Name: "img", Binary: "aitimg"}}, true
	})
	SetExecForTest(func(_ context.Context, _ string, _ []string, _ string, _ io.Reader, out, _ io.Writer) error {
		_, _ = out.Write([]byte(strings.Repeat("a", webconst.MaxOutputBytes+8)))
		return nil
	})
	got, err := Run(context.Background(), "img", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Truncated || len(got.Stdout) != webconst.MaxOutputBytes {
		t.Fatalf("truncated=%v len=%d", got.Truncated, len(got.Stdout))
	}
}
