package document

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Document struct { Source, Content string }
type Chunk struct { ID, Source, Content string; Position int }

func LoadFromDir(dir string) ([]Document, error) {
	var docs []Document
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil { return err }
		if entry.IsDir() || strings.ToLower(filepath.Ext(path)) != ".md" { return nil }
		data, err := os.ReadFile(path); if err != nil { return fmt.Errorf("read %s: %w", path, err) }
		docs = append(docs, Document{Source:path, Content:string(data)}); return nil
	})
	if os.IsNotExist(err) { return nil, nil }
	return docs, err
}

func SplitByParagraph(docs []Document) []Chunk {
	var chunks []Chunk
	for _, doc := range docs { pos := 0; for _, part := range strings.Split(doc.Content, "\n\n") {
		text := strings.TrimSpace(part); if text == "" { continue }; pos++
		chunks = append(chunks, Chunk{ID:fmt.Sprintf("%s-%d", doc.Source, pos), Source:doc.Source, Content:text, Position:pos})
	} }
	return chunks
}
