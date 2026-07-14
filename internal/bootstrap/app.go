package bootstrap

import (
	"agent-template/internal/agent"
	"agent-template/internal/config"
	"agent-template/internal/converter"
	"agent-template/internal/document"
	"agent-template/internal/eval"
	"agent-template/internal/handler"
	"agent-template/internal/intent"
	"agent-template/internal/knowledge"
	"agent-template/internal/llm"
	"agent-template/internal/retriever"
	"agent-template/internal/security"
	"agent-template/internal/session"
	"agent-template/internal/upload"
	"fmt"
	"time"
)

type App struct {
	ChatHandler   handler.ChatHandler
	StreamHandler handler.StreamHandler
	FileHandler   handler.FileHandler
}

func New(cfg *config.Config) (*App, error) {
	docs, e := document.LoadFromDir(cfg.RAG.DocsDir)
	if e != nil {
		return nil, fmt.Errorf("load documents: %w", e)
	}
	chunks := document.SplitByParagraph(docs)
	kb := knowledge.NewRegistry()
	kb.Register(&knowledge.KnowledgeBase{ID: "default", Name: "Default", Chunks: chunks})
	var client llm.Client = llm.MockClient{}
	if cfg.LLM.Mode != "mock" {
		client = llm.NewOpenAICompatibleClient(cfg.LLM.APIKey, cfg.LLM.BaseURL, cfg.LLM.Model, cfg.LLM.Timeout)
	}
	a, e := agent.New(agent.Options{LLM: client, Retriever: retriever.NewKeywordRetriever(chunks), Classifier: intent.RuleClassifier{}, Sessions: session.NewMemoryStore(cfg.Session.MaxMessages), Evaluator: eval.Simple{}, Guard: security.Guard{}, TopK: cfg.RAG.TopK})
	if e != nil {
		return nil, e
	}
	store := upload.NewStore()
	uploadSvc := &upload.Service{Dir: cfg.Upload.Dir, MaxSize: cfg.Upload.MaxSizeMB << 20, Converters: converter.NewRegistry(converter.TextConverter{Ext: ".md", Title: "# 上传 Markdown"}, converter.TextConverter{Ext: ".txt", Title: "# 上传文本"}, converter.DOCXConverter{}), Store: store}
	var stream llm.StreamClient = llm.MockClient{}
	if s, ok := client.(llm.StreamClient); ok {
		stream = s
	}
	_ = kb
	_ = time.Second
	return &App{ChatHandler: handler.ChatHandler{Agent: a}, StreamHandler: handler.StreamHandler{Agent: a, Client: stream}, FileHandler: handler.FileHandler{Service: uploadSvc}}, nil
}
