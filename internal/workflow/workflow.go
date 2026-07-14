package workflow

import (
	"agent-template/internal/tool"
	"context"
	"fmt"
)

type Context struct {
	SessionID, Question string
	Variables, Results  map[string]any
}

func NewContext(sessionID, question string) *Context {
	return &Context{sessionID, question, map[string]any{}, map[string]any{}}
}

type Node interface {
	Name() string
	Execute(context.Context, *Context) error
}
type Workflow struct {
	Name  string
	Nodes []Node
}
type Executor struct{}

func (Executor) Run(ctx context.Context, w *Workflow, c *Context) error {
	for _, n := range w.Nodes {
		if e := n.Execute(ctx, c); e != nil {
			return fmt.Errorf("node %s: %w", n.Name(), e)
		}
	}
	return nil
}

type ToolNode struct {
	NameValue, InputKey, OutputKey string
	Tool                           tool.Tool
}

func (n ToolNode) Name() string { return n.NameValue }

func (n ToolNode) Execute(ctx context.Context, w *Context) error {
	in, _ := w.Variables[n.InputKey].(string)
	if in == "" {
		in = w.Question
	}
	out, e := n.Tool.Execute(ctx, in)
	if e != nil {
		return e
	}
	w.Results[n.OutputKey] = out
	return nil
}
