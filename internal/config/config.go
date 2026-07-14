package config

import (
	"fmt"
	"os"
	"time"
	"gopkg.in/yaml.v3"
)

type Config struct { Server ServerConfig `yaml:"server"`; LLM LLMConfig `yaml:"llm"`; RAG RAGConfig `yaml:"rag"`; Upload UploadConfig `yaml:"upload"`; Knowledge KnowledgeConfig `yaml:"knowledge"`; Session SessionConfig `yaml:"session"`; Tool ToolConfig `yaml:"tool"` }
type ServerConfig struct { Addr string `yaml:"addr"` }
type LLMConfig struct { Mode string `yaml:"mode"`; BaseURL string `yaml:"base_url"`; APIKey string `yaml:"api_key"`; Model string `yaml:"model"`; Timeout time.Duration `yaml:"timeout"` }
type RAGConfig struct { DocsDir string `yaml:"docs_dir"`; TopK int `yaml:"top_k"`; Mode string `yaml:"mode"` }
type UploadConfig struct { Dir string `yaml:"dir"`; MaxSizeMB int64 `yaml:"max_size_mb"` }
type KnowledgeConfig struct { RootDir string `yaml:"root_dir"` }
type SessionConfig struct { MaxMessages int `yaml:"max_messages"` }
type ToolConfig struct { HTTP struct { AllowHosts []string `yaml:"allow_hosts"` } `yaml:"http"` }

func Load(path string) (*Config,error) { data,err:=os.ReadFile(path); if err!=nil{return nil,fmt.Errorf("read config: %w",err)}; var cfg Config; if err:=yaml.Unmarshal(data,&cfg);err!=nil{return nil,fmt.Errorf("parse config: %w",err)}; if cfg.Server.Addr=="" { cfg.Server.Addr=":8080" }; if cfg.LLM.Timeout==0 {cfg.LLM.Timeout=60*time.Second}; return &cfg,nil }
func LoadFromEnvOrFile() (*Config,error) { path:=os.Getenv("CONFIG_PATH"); if path=="" {path="configs/local.yaml"}; cfg,err:=Load(path);if err!=nil{return nil,err}; for _,v:=range []struct{key string; dst *string}{{"LLM_MODE",&cfg.LLM.Mode},{"LLM_API_KEY",&cfg.LLM.APIKey},{"LLM_BASE_URL",&cfg.LLM.BaseURL},{"LLM_MODEL",&cfg.LLM.Model}} {if s:=os.Getenv(v.key);s!="" {*v.dst=s}}; return cfg,nil }
