package agent_test

import (
	"agent-template/internal/agent"
	"agent-template/internal/llm"
	"agent-template/internal/model"
	"context"
	"testing"
)

func TestAgentRejectsEmptyQuestion(t *testing.T) {
	a, e := agent.New(agent.Options{LLM: llm.MockClient{}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.Chat(context.Background(), model.ChatRequest{}); e == nil {
		t.Fatal("expected error")
	}
}
