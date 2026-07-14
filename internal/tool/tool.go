package tool
import("context";"encoding/json";"fmt";"io";"net/http";"net/url";"os";"path/filepath";"regexp";"strings";"time")
type Tool interface{Name()string;Description()string;Execute(context.Context,string)(string,error)}
type Registry struct{tools map[string]Tool}
func NewRegistry()*Registry{return &Registry{map[string]Tool{}}}
func(r *Registry)Register(t Tool){r.tools[t.Name()]=t}
func(r *Registry)Get(name string)(Tool,bool){t,ok:=r.tools[name];return t,ok}
func Route(question string)string{s:=strings.ToLower(question);if strings.Contains(s,"读取")||strings.Contains(s,"查看文件"){return "file_reader"};if strings.Contains(s,"error")||strings.Contains(s,"日志"){return "log_analyzer"};return ""}
type FileReader struct{RootDir string}
func(FileReader)Name()string{return "file_reader"};func(FileReader)Description()string{return "读取安全目录内的文件"}
func(t FileReader)Execute(_ context.Context,input string)(string,error){root,e:=filepath.Abs(t.RootDir);if e!=nil{return "",e};full,e:=filepath.Abs(filepath.Join(root,input));if e!=nil{return "",e};if full!=root&&!strings.HasPrefix(full,root+string(filepath.Separator)){return "",fmt.Errorf("path not allowed")};b,e:=os.ReadFile(full);if e!=nil{return "",e};return string(b),nil}
type LogAnalysisResult struct{ErrorType string `json:"error_type"`;RequestID string `json:"request_id"`;TraceID string `json:"trace_id"`;StatusCode string `json:"status_code"`;RootCause string `json:"root_cause"`;Suggestions []string `json:"suggestions"`}
type LogAnalyzer struct{}
func(LogAnalyzer)Name()string{return "log_analyzer"};func(LogAnalyzer)Description()string{return "分析服务日志"}
func(LogAnalyzer)Execute(_ context.Context,input string)(string,error){typ:=classify(input);cause,suggestions:=suggest(typ);get:=func(k string)string{m:=regexp.MustCompile(k+`[:=]([A-Za-z0-9_\-.]+)`).FindStringSubmatch(input);if len(m)>1{return m[1]};return ""};b,e:=json.Marshal(LogAnalysisResult{typ,get("request_id"),get("trace_id"),get("status"),cause,suggestions});return string(b),e}
func classify(s string)string{s=strings.ToLower(s);for _,v:=range []struct{k,v string}{{"502","gateway_502"},{"401","auth_401"},{"403","auth_403"},{"405","method_405"},{"timeout","timeout"},{"panic","panic"}}{if strings.Contains(s,v.k){return v.v}};return "unknown"}
func suggest(t string)(string,[]string){switch t{case "gateway_502":return "网关或上游服务异常",[]string{"检查上游服务","检查超时配置"};case "auth_401":return "认证失败",[]string{"检查 token/session"};case "method_405":return "请求方法不被允许",[]string{"确认接口方法"};default:return "暂未识别明确根因",[]string{"补充完整日志"}}}
type HTTPClient struct{client *http.Client;allow map[string]bool}
func NewHTTPClient(hosts []string)*HTTPClient{m:=map[string]bool{};for _,h:=range hosts{m[h]=true};return &HTTPClient{&http.Client{Timeout:10*time.Second},m}}
func(c *HTTPClient)allowed(raw string)error{u,e:=url.Parse(raw);if e!=nil{return e};if u.Scheme!="http"&&u.Scheme!="https"{return fmt.Errorf("scheme not allowed")};if !c.allow[u.Hostname()]{return fmt.Errorf("host not allowed: %s",u.Hostname())};return nil}
type HTTPGet struct{Client *HTTPClient};func(HTTPGet)Name()string{return "http_get"};func(HTTPGet)Description()string{return "受控 HTTP GET"};func(t HTTPGet)Execute(ctx context.Context,input string)(string,error){if e:=t.Client.allowed(input);e!=nil{return "",e};req,e:=http.NewRequestWithContext(ctx,http.MethodGet,input,nil);if e!=nil{return "",e};return t.Client.do(req)}
type HTTPPost struct{Client *HTTPClient};func(HTTPPost)Name()string{return "http_post"};func(HTTPPost)Description()string{return "受控 HTTP POST"};func(t HTTPPost)Execute(ctx context.Context,input string)(string,error){var in struct{URL string `json:"url"`;Headers map[string]string `json:"headers"`;Body string `json:"body"`};if e:=json.Unmarshal([]byte(input),&in);e!=nil{return "",e};if e:=t.Client.allowed(in.URL);e!=nil{return "",e};req,e:=http.NewRequestWithContext(ctx,http.MethodPost,in.URL,strings.NewReader(in.Body));if e!=nil{return "",e};for k,v:=range in.Headers{req.Header.Set(k,v)};return t.Client.do(req)}
func(c *HTTPClient)do(req *http.Request)(string,error){resp,e:=c.client.Do(req);if e!=nil{return "",e};defer resp.Body.Close();b,e:=io.ReadAll(io.LimitReader(resp.Body,1<<20));if e!=nil{return "",e};return fmt.Sprintf("status=%d\nbody=%s",resp.StatusCode,b),nil}
