package handler

import (
	"agent-template/internal/agent"
	"agent-template/internal/llm"
	"agent-template/internal/model"
	"agent-template/internal/upload"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type ChatHandler struct{ Agent *agent.Agent }

func (h ChatHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	defer r.Body.Close()
	var req model.ChatRequest
	if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	out, e := h.Agent.Chat(r.Context(), req)
	if e != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": e.Error()})
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type FileHandler struct{ Service *upload.Service }

func (h FileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if e := r.ParseMultipartForm(h.Service.MaxSize); e != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": e.Error()})
		return
	}
	f, header, e := r.FormFile("file")
	if e != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file is required"})
		return
	}
	defer f.Close()
	id, _, e := h.Service.Save(r.Context(), f, header)
	if e != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": e.Error()})
		return
	}
	writeJSON(w, http.StatusOK, model.UploadResponse{FileID: id, FileName: header.Filename, Size: header.Size})
}

type StreamHandler struct {
	Agent  *agent.Agent
	Client llm.StreamClient
}

func (h StreamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unsupported", http.StatusInternalServerError)
		return
	}
	var req model.ChatRequest
	if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	result, e := h.Agent.Chat(r.Context(), req)
	if e != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", escape(e.Error()))
		flusher.Flush()
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	ch, errs := h.Client.Stream(r.Context(), result.Answer)
	for ch != nil || errs != nil {
		select {
		case s, ok := <-ch:
			if !ok {
				ch = nil
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", escape(s))
			flusher.Flush()
		case e, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if e != nil {
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", escape(e.Error()))
				flusher.Flush()
			}
			errs = nil
		case <-r.Context().Done():
			return
		}
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
	flusher.Flush()
}
func escape(s string) string { return strings.ReplaceAll(s, "\n", "\\n") }
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if e := json.NewEncoder(w).Encode(v); e != nil {
		http.Error(w, "encode response", http.StatusInternalServerError)
	}
}
