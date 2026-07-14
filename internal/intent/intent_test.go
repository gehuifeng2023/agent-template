package intent_test

import (
	"agent-template/internal/intent"
	"context"
	"testing"
)

func TestRuleClassifier(t *testing.T) {
	tests := map[string]int{"什么是 RAG？": 0, "failed status=502": 1, "请总结这段内容": 2, "帮我做任务拆解": 3}
	want := []intent.Type{intent.TypeChat, intent.TypeLogAnalysis, intent.TypeSummarize, intent.TypeTaskBreakdown}
	for in, i := range tests {
		got, _ := (intent.RuleClassifier{}).Classify(context.Background(), in)
		if got != want[i] {
			t.Fatalf("%q: got %s", in, got)
		}
	}
}
