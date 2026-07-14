package session
import("context";"strings";"sync";"time")
type Role string
const(RoleUser Role="user";RoleAssistant Role="assistant")
type Message struct{Role Role;Content string;CreatedAt time.Time}
type Store interface{Append(context.Context,string,...Message)error;Recent(context.Context,string,int)([]Message,error)}
type MemoryStore struct{mu sync.RWMutex;data map[string][]Message;max int}
func NewMemoryStore(max int)*MemoryStore{if max<=0{max=30};return &MemoryStore{data:map[string][]Message{},max:max}}
func(s *MemoryStore)Append(_ context.Context,id string,msgs ...Message)error{id=strings.TrimSpace(id);if id==""{return nil};s.mu.Lock();defer s.mu.Unlock();s.data[id]=append(s.data[id],msgs...);if len(s.data[id])>s.max{s.data[id]=s.data[id][len(s.data[id])-s.max:]};return nil}
func(s *MemoryStore)Recent(_ context.Context,id string,limit int)([]Message,error){s.mu.RLock();defer s.mu.RUnlock();a:=s.data[strings.TrimSpace(id)];if limit<=0||limit>len(a){limit=len(a)};return append([]Message(nil),a[len(a)-limit:]...),nil}
