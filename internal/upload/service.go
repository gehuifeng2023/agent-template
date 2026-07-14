package upload

import (
	"agent-template/internal/converter"
	"agent-template/internal/document"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Store struct {
	mu     sync.RWMutex
	chunks map[string][]document.Chunk
}

func NewStore() *Store                             { return &Store{chunks: map[string][]document.Chunk{}} }
func (s *Store) Put(id string, c []document.Chunk) { s.mu.Lock(); defer s.mu.Unlock(); s.chunks[id] = c }
func (s *Store) Get(id string) []document.Chunk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]document.Chunk(nil), s.chunks[id]...)
}

type Service struct {
	Dir        string
	MaxSize    int64
	Converters *converter.Registry
	Store      *Store
}

func (s *Service) Save(ctx context.Context, file multipart.File, header *multipart.FileHeader) (string, string, error) {
	if s.MaxSize <= 0 {
		s.MaxSize = 20 << 20
	}
	if header.Size > s.MaxSize {
		return "", "", fmt.Errorf("file too large")
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".md" && ext != ".txt" && ext != ".docx" {
		return "", "", fmt.Errorf("unsupported file type: %s", ext)
	}
	id := fmt.Sprintf("f-%d", time.Now().UnixNano())
	dir := filepath.Join(s.Dir, time.Now().Format("2006-01-02"))
	if e := os.MkdirAll(dir, 0755); e != nil {
		return "", "", e
	}
	path := filepath.Join(dir, id+ext)
	out, e := os.Create(path)
	if e != nil {
		return "", "", e
	}
	_, e = io.Copy(out, io.LimitReader(file, s.MaxSize+1))
	closeErr := out.Close()
	if e != nil {
		return "", "", e
	}
	if closeErr != nil {
		return "", "", closeErr
	}
	markdown, e := s.Converters.Convert(ctx, path)
	if e != nil {
		return "", "", fmt.Errorf("convert upload: %w", e)
	}
	s.Store.Put(id, document.SplitByParagraph([]document.Document{{Source: path, Content: markdown}}))
	return id, path, nil
}
