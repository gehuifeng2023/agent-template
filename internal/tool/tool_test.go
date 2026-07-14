package tool_test

import (
	"agent-template/internal/tool"
	"context"
	"testing"
)

func TestFileReaderRejectsTraversal(t *testing.T) {
	_, e := (tool.FileReader{RootDir: t.TempDir()}).Execute(context.Background(), "../secret")
	if e == nil {
		t.Fatal("expected traversal rejection")
	}
}
func TestLogAnalyzerClassifies502(t *testing.T) {
	s, e := (tool.LogAnalyzer{}).Execute(context.Background(), "status=502 request_id=a")
	if e != nil || s == "" {
		t.Fatalf("%s %v", s, e)
	}
}
