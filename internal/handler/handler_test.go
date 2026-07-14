package handler_test

import (
	"agent-template/internal/agent"
	"agent-template/internal/handler"
	"agent-template/internal/llm"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChatHandlerRejectsGet(t *testing.T) {
	a, _ := agent.New(agent.Options{LLM: llm.MockClient{}})
	r := httptest.NewRequest(http.MethodGet, "/api/v1/chat", bytes.NewBuffer(nil))
	w := httptest.NewRecorder()
	(handler.ChatHandler{Agent: a}).ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d", w.Code)
	}
}
