package intent
import("context";"strings")
type Type string
const(TypeChat Type="chat";TypeLogAnalysis Type="log_analysis";TypeSummarize Type="summarize";TypeTaskBreakdown Type="task_breakdown")
type Classifier interface{Classify(context.Context,string)(Type,error)}
type RuleClassifier struct{}
func (RuleClassifier) Classify(_ context.Context,input string)(Type,error){s:=strings.ToLower(strings.TrimSpace(input)); for _,w:=range []string{"error","warn","panic","timeout","failed","502","401","403","405","request_id","trace_id","nginx","pod"}{if strings.Contains(s,w){return TypeLogAnalysis,nil}};for _,w:=range []string{"总结","摘要","概括","summarize","summary"}{if strings.Contains(s,w){return TypeSummarize,nil}};for _,w:=range []string{"任务拆解","开发计划","实施计划","需求拆解","里程碑","todo"}{if strings.Contains(s,w){return TypeTaskBreakdown,nil}};return TypeChat,nil}
