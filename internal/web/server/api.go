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
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"github.com/os-artificer/AiT/internal/web/tool"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

const (
	errUnknownTool   = "unknown tool"
	errJSONOnly      = "content type must be application/json"
	errBadJSON       = "invalid JSON body"
	errMethod        = "method not allowed"
	jsonErrorKey     = "error"
	contentTypeJSON  = "application/json; charset=utf-8"
	contentTypePlain = "text/plain; charset=utf-8"
	pathIDKey        = "id"
)

type errorBody struct {
	Error string `json:"error"`
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set(webconst.HeaderContentType, contentTypePlain)
	_, _ = io.WriteString(w, webconst.HealthBody)
}

func (s *Server) handleListTools(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.reg.List())
}

func (s *Server) handleGetTool(w http.ResponseWriter, r *http.Request) {
	t, ok := s.reg.Lookup(r.PathValue(pathIDKey))
	if !ok {
		writeAPIError(w, http.StatusNotFound, errUnknownTool)
		return
	}
	writeJSON(w, http.StatusOK, t.Spec())
}

func (s *Server) handleRunTool(w http.ResponseWriter, r *http.Request) {
	if !jsonContentType(r.Header.Get(webconst.HeaderContentType)) {
		writeAPIError(w, http.StatusUnsupportedMediaType, errJSONOnly)
		return
	}

	t, ok := s.reg.Lookup(r.PathValue(pathIDKey))
	if !ok {
		writeAPIError(w, http.StatusNotFound, errUnknownTool)
		return
	}

	in, err := decodeInput(w, r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, errBadJSON)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), webconst.RunTimeout)
	defer cancel()
	result, err := t.Run(ctx, in)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func decodeInput(w http.ResponseWriter, r *http.Request) (tool.Input, error) {
	r.Body = http.MaxBytesReader(w, r.Body, webconst.MaxBodyBytes)
	defer r.Body.Close()
	var in tool.Input
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		return nil, err
	}
	if in == nil {
		in = tool.Input{}
	}
	return in, nil
}

func jsonContentType(header string) bool {
	media, _, err := mime.ParseMediaType(header)
	return err == nil && media == webconst.ContentTypeJSON
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(webconst.HeaderContentType, contentTypeJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}
