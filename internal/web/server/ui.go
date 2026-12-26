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

package server

import (
	"io"
	"net/http"

	"github.com/os-artificer/AiT/internal/web/ui"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

const (
	contentTypeHTML = "text/html; charset=utf-8"
	contentTypeJS   = "text/javascript; charset=utf-8"
	contentTypeCSS  = "text/css; charset=utf-8"
	staticAppJS     = "app.js"
	staticAppCSS    = "app.css"
	staticNameKey   = "name"
	errPageMissing  = "page not found"
	htmlErrorPrefix = "<!DOCTYPE html><html><body><p>"
	htmlErrorSuffix = "</p></body></html>"
)

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue(staticNameKey) {
	case staticAppJS:
		w.Header().Set(webconst.HeaderContentType, contentTypeJS)
		_, _ = w.Write(ui.AppJS)
	case staticAppCSS:
		w.Header().Set(webconst.HeaderContentType, contentTypeCSS)
		_, _ = w.Write(ui.AppCSS)
	default:
		writeHTMLError(w, http.StatusNotFound, errPageMissing)
	}
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != pathRoot {
		writeHTMLError(w, http.StatusNotFound, errPageMissing)
		return
	}
	writeStatic(w, ui.IndexHTML)
}

func (s *Server) handleToolPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.reg.Lookup(r.PathValue(pathIDKey)); !ok {
		writeHTMLError(w, http.StatusNotFound, errUnknownTool)
		return
	}
	writeStatic(w, ui.IndexHTML)
}

func writeStatic(w http.ResponseWriter, body []byte) {
	w.Header().Set(webconst.HeaderContentType, contentTypeHTML)
	_, _ = w.Write(body)
}

func writeHTMLError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set(webconst.HeaderContentType, contentTypeHTML)
	w.WriteHeader(status)
	_, _ = io.WriteString(w, htmlErrorPrefix+msg+htmlErrorSuffix)
}
