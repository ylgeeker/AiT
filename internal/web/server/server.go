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

// Package server serves the loopback online-tools HTTP API and UI.
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/os-artificer/AiT/internal/web/tool"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

// Server is the loopback HTTP server for registered online tools.
type Server struct {
	reg *tool.Registry
}

// New returns a Server that executes tools from reg.
// reg must be non-nil and already populated.
func New(reg *tool.Registry) *Server {
	return &Server{reg: reg}
}

// Handler returns the guarded HTTP handler. Tests use this without binding a port.
func (s *Server) Handler() http.Handler {
	return guard(s.routes())
}

// ListenAndServe binds addr, prints the public URL, and serves until ctx is cancelled.
// addr must already pass ValidateListen. stdout receives the bound URL.
// Returns a listen error or a non-ErrServerClosed serve error.
func (s *Server) ListenAndServe(ctx context.Context, addr string, stdout io.Writer) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	url := PublicURL(ln.Addr())
	if _, err := fmt.Fprintln(stdout, url); err != nil {
		_ = ln.Close()
		return err
	}

	httpSrv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: webconst.RunTimeout,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.Serve(ln) }()

	var runErr error
	select {
	case <-ctx.Done():
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	}

	shutCtx, cancel := context.WithTimeout(context.Background(), webconst.ShutdownWait)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
	return runErr
}
