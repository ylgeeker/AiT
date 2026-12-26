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
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/web/webconst"
)

const helperEnv = "AITWEB_SYSCMD_HELPER"

func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		return
	}
	switch os.Getenv("AITWEB_SYSCMD_MODE") {
	case "stdin":
		buf := make([]byte, 8)
		n, _ := os.Stdin.Read(buf)
		fmt.Printf("n=%d", n)
	case "flood":
		fmt.Print(strings.Repeat("b", webconst.MaxOutputBytes+8))
	}
	os.Exit(0)
}

// TestRun_ProductWhitelistEmpty covers WT5.
func TestRun_ProductWhitelistEmpty(t *testing.T) {
	ResetForTest()
	_, err := Run(context.Background(), "ping", nil)
	if err == nil || !strings.Contains(err.Error(), "whitelist") {
		t.Fatalf("err=%v", err)
	}
}

func helperEntry(mode string) Entry {
	return Entry{
		Name:   "helper",
		Binary: os.Args[0],
		Args: func(map[string]string) ([]string, error) {
			return []string{"-test.run=TestHelperProcess"}, nil
		},
	}
}

func withHelper(t *testing.T, mode string) {
	t.Helper()
	ResetForTest()
	t.Cleanup(ResetForTest)
	t.Setenv(helperEnv, "1")
	t.Setenv("AITWEB_SYSCMD_MODE", mode)
	SetWhitelistForTest(map[string]Entry{"helper": helperEntry(mode)})
	SetLookPathForTest(func(string) (string, error) { return os.Args[0], nil })
}

// TestRun_EmptyStdin covers WT5d for syscmd.
func TestRun_EmptyStdin(t *testing.T) {
	withHelper(t, "stdin")
	got, err := Run(context.Background(), "helper", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Stdout, "n=0") {
		t.Fatalf("stdout=%q stderr=%q", got.Stdout, got.Stderr)
	}
}

// TestRun_TruncatesOutput covers WT5e for syscmd.
func TestRun_TruncatesOutput(t *testing.T) {
	withHelper(t, "flood")
	got, err := Run(context.Background(), "helper", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Truncated || len(got.Stdout) != webconst.MaxOutputBytes {
		t.Fatalf("truncated=%v len=%d", got.Truncated, len(got.Stdout))
	}
}
