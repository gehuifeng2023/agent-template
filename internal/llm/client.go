package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client interface { Generate(context.Context,string)(string,error) }
type StreamClient interface { Stream(context.Context,string)(<-chan string,<-chan error) }
type MockClient struct{}
func (MockClient) Generate(_ context.Context,p string)(string,error){return "Mock LLM 返回：\n"+p,nil}
func (MockClient) Stream(ctx context.Context,p string)(<-chan string,<-chan error){out:=make(chan string); errs:=make(chan error,1); go func(){defer close(out);defer close(errs);for _,part:=range []string{"正在分析...","\n结论：","这是流式输出示例。"}{select{case <-ctx.Done(): errs<-ctx.Err();return;case out<-part:}}}();return out,errs}
type OpenAICompatibleClient struct { APIKey,BaseURL,Model string; HTTP *http.Client }
func NewOpenAICompatibleClient(key,url,model string,timeout time.Duration)*OpenAICompatibleClient{if url=="" {url="https://api.openai.com/v1/chat/completions"};return &OpenAICompatibleClient{key,url,model,&http.Client{Timeout:timeout}}}
func (c *OpenAICompatibleClient) Generate(ctx context.Context,prompt string)(string,error){body,_:=json.Marshal(struct{Model string `json:"model"`;Messages []struct{Role string `json:"role"`;Content string `json:"content"`} `json:"messages"`}{Model:c.Model,Messages:[]struct{Role string `json:"role"`;Content string `json:"content"`}{{"user",prompt}}}); req,err:=http.NewRequestWithContext(ctx,http.MethodPost,c.BaseURL,bytes.NewReader(body));if err!=nil{return "",err};req.Header.Set("Content-Type","application/json");if c.APIKey!=""{req.Header.Set("Authorization","Bearer "+c.APIKey)};resp,err:=c.HTTP.Do(req);if err!=nil{return "",err};defer resp.Body.Close();data,err:=io.ReadAll(io.LimitReader(resp.Body,2<<20));if err!=nil{return "",err};if resp.StatusCode/100!=2{return "",fmt.Errorf("llm status=%d body=%s",resp.StatusCode,data)};var out struct{Choices []struct{Message struct{Content string `json:"content"`} `json:"message"`} `json:"choices"`};if err:=json.Unmarshal(data,&out);err!=nil{return "",err};if len(out.Choices)==0{return "",fmt.Errorf("empty llm response")};return out.Choices[0].Message.Content,nil}
