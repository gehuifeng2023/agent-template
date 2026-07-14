package agent

import (
	"agent-template/internal/document"
	"agent-template/internal/eval"
	"agent-template/internal/intent"
	"agent-template/internal/llm"
	"agent-template/internal/model"
	"agent-template/internal/prompt"
	"agent-template/internal/retriever"
	"agent-template/internal/security"
	"agent-template/internal/session"
	"context"
	"fmt"
	"strings"
	"time"
)

type Options struct {
	LLM        llm.Client
	Retriever  retriever.Retriever
	Classifier intent.Classifier
	Sessions   session.Store
	Evaluator  eval.Evaluator
	Guard      security.Guard
	TopK       int
}
type Agent struct {
	llm        llm.Client
	retriever  retriever.Retriever
	classifier intent.Classifier
	sessions   session.Store
	evaluator  eval.Evaluator
	guard      security.Guard
	topK       int
}

func New(o Options) (*Agent, error) {
	if o.LLM == nil {
		return nil, fmt.Errorf("llm is required")
	}
	if o.Classifier == nil {
		o.Classifier = intent.RuleClassifier{}
	}
	if o.Sessions == nil {
		o.Sessions = session.NewMemoryStore(30)
	}
	if o.Evaluator == nil {
		o.Evaluator = eval.Simple{}
	}
	if o.TopK <= 0 {
		o.TopK = 3
	}
	return &Agent{o.LLM, o.Retriever, o.Classifier, o.Sessions, o.Evaluator, o.Guard, o.TopK}, nil
}
func (a *Agent) Chat(ctx context.Context, req model.ChatRequest) (model.ChatResponse, error) {
	question := strings.TrimSpace(req.Question)
	if question == "" {
		return model.ChatResponse{}, fmt.Errorf("question is empty")
	}
	if d := a.guard.CheckUserInput(question); !d.Allowed {
		return model.ChatResponse{}, fmt.Errorf("%s", d.Reason)
	}
	typ, err := a.resolve(ctx, question, req.Type)
	if err != nil {
		return model.ChatResponse{}, err
	}
	history, err := a.sessions.Recent(ctx, req.SessionID, 20)
	if err != nil {
		return model.ChatResponse{}, err
	}
	var chunks []document.Chunk
	var p string
	if typ == intent.TypeChat && a.retriever != nil {
		chunks, err = a.retriever.Retrieve(ctx, question, a.topK)
		if err != nil {
			return model.ChatResponse{}, fmt.Errorf("retrieve: %w", err)
		}
		if len(chunks) > 0 || looksLikeDocumentQuestion(question) {
			p = prompt.BuildStrictRAGPrompt(question, chunks, history)
		}
	}
	if p == "" {
		p = prompt.Build(toPrompt(typ), prompt.WithHistory(question, history))
	}
	answer, err := a.llm.Generate(ctx, p)
	if err != nil {
		return model.ChatResponse{}, fmt.Errorf("generate: %w", err)
	}
	sources := buildSources(chunks)
	now := time.Now()
	if err := a.sessions.Append(ctx, req.SessionID, session.Message{Role: session.RoleUser, Content: question, CreatedAt: now}, session.Message{Role: session.RoleAssistant, Content: answer, CreatedAt: now}); err != nil {
		return model.ChatResponse{}, err
	}
	return model.ChatResponse{SessionID: req.SessionID, Answer: answer, Type: string(typ), Sources: sources, Quality: a.evaluator.Evaluate(answer, sources)}, nil
}
func (a *Agent) resolve(ctx context.Context, q, requested string) (intent.Type, error) {
	if requested != "" {
		t := intent.Type(requested)
		switch t {
		case intent.TypeChat, intent.TypeLogAnalysis, intent.TypeSummarize, intent.TypeTaskBreakdown:
			return t, nil
		}
		return "", fmt.Errorf("unsupported type: %s", requested)
	}
	return a.classifier.Classify(ctx, q)
}
func toPrompt(t intent.Type) prompt.Type { return prompt.Type(t) }
func looksLikeDocumentQuestion(q string) bool {
	q = strings.ToLower(q)
	for _, w := range []string{"文档", "知识库", "根据", "这份", "有没有提到", "接口文档"} {
		if strings.Contains(q, w) {
			return true
		}
	}
	return false
}
func buildSources(chunks []document.Chunk) []model.Source {
	out := make([]model.Source, 0, len(chunks))
	for _, c := range chunks {
		out = append(out, model.Source{File: c.Source, ChunkID: c.ID, Content: truncate(c.Content, 240), Position: c.Position})
	}
	return out
}
func truncate(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "..."
}
