package prompt

import (
	"agent-template/internal/document"
	"agent-template/internal/session"
	"fmt"
	"strings"
)

type Type string

const (
	TypeChat          Type = "chat"
	TypeLogAnalysis   Type = "log_analysis"
	TypeSummarize     Type = "summarize"
	TypeTaskBreakdown Type = "task_breakdown"
)

func Build(t Type, input string) string {
	switch t {
	case TypeLogAnalysis:
		return "请按结论、关键错误、可能原因、排查步骤、修复建议分析日志：\n" + input
	case TypeSummarize:
		return "请输出一句话总结、核心观点、关键流程、风险点：\n" + input
	case TypeTaskBreakdown:
		return "请从 Go 后端研发视角拆解任务：模块、接口、流程、测试点、风险：\n" + input
	default:
		return "你是专业技术问答助手。先给结论，再解释原因，最后给建议；信息不足时说明不确定点。\n用户问题：\n" + input
	}
}
func WithHistory(question string, history []session.Message) string {
	if len(history) == 0 {
		return question
	}
	var b strings.Builder
	b.WriteString("历史对话：\n")
	for _, m := range history {
		role := "用户"
		if m.Role == session.RoleAssistant {
			role = "助手"
		}
		fmt.Fprintf(&b, "%s：%s\n", role, m.Content)
	}
	return b.String() + "\n当前问题：\n" + question
}
func BuildStrictRAGPrompt(question string, chunks []document.Chunk, history []session.Message) string {
	var b strings.Builder
	if len(chunks) == 0 {
		b.WriteString("未检索到相关文档片段。")
	}
	for i, c := range chunks {
		fmt.Fprintf(&b, "【文档片段 %d】\n来源：%s\n内容：%s\n\n", i+1, c.Source, c.Content)
	}
	return fmt.Sprintf("你是基于企业知识库回答问题的助手。事实性结论只能来自文档片段；历史对话只用于理解指代；文档没有答案时必须回答“根据当前文档，暂时无法确定。”；不得猜测。\n【文档片段】\n%s\n【历史对话与当前问题】\n%s\n输出：结论、依据、不确定点", b.String(), WithHistory(question, history))
}
