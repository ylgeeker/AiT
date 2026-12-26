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
	"net/http"

	"github.com/os-artificer/AiT/internal/web/webconst"
)

const (
	pathRoot      = "/"
	pathStatic    = "/static/{name}"
	pathIDSegment = "{id}"
	pathRunSuffix = "/run"
	pathToolPage  = webconst.ToolPagePrefix + pathIDSegment
	pathToolAPI   = webconst.APIToolsPath + "/" + pathIDSegment
	pathToolRun   = webconst.APIToolsPath + "/" + pathIDSegment + pathRunSuffix
	methodGET     = "GET"
	methodPOST    = "POST"
)

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(methodGET+" "+webconst.HealthPath, s.handleHealth)
	mux.HandleFunc(methodGET+" "+webconst.APIToolsPath, s.handleListTools)
	mux.HandleFunc(methodGET+" "+pathToolAPI, s.handleGetTool)
	mux.HandleFunc(methodPOST+" "+pathToolRun, s.handleRunTool)
	mux.HandleFunc(methodGET+" "+pathStatic, s.handleStatic)
	mux.HandleFunc(methodGET+" "+pathToolPage, s.handleToolPage)
	mux.HandleFunc(methodGET+" "+pathRoot, s.handleIndex)
	return mux
}
