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

// Package serve implements the aitweb serve command.
package serve

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
	"github.com/os-artificer/AiT/internal/web/webconst"

	"github.com/spf13/cobra"
)

const serveShort = "Listen on loopback and serve the online-tools UI"

// New returns the serve Cobra command.
func New() *cobra.Command {
	var listen string
	cmd := &cobra.Command{
		Use:   webconst.CmdServe,
		Short: serveShort,
		RunE: func(cmd *cobra.Command, _ []string) error {
			parent := cmd.Context()
			if parent == nil {
				parent = context.Background()
			}
			ctx, stop := signal.NotifyContext(parent, os.Interrupt)
			defer stop()
			return Serve(ctx, listen, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&listen, webconst.ListenFlag, "", "HTTP listen address (default "+webconst.DefaultListen+")")
	cmd.SilenceUsage = true
	cmd.Long = fmt.Sprintf("Run '%s --help' for usage and examples.", toolname.WebCLI(webconst.CmdServe))
	pkghelpdoc.Bind(cmd, WriteHelp)
	return cmd
}
