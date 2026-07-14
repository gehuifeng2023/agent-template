package model

type ChatRequest struct {
	SessionID        string   `json:"session_id,omitempty"`
	KnowledgeBaseIDs []string `json:"knowledge_base_ids,omitempty"`
	FileIDs          []string `json:"file_ids,omitempty"`
	Question         string   `json:"question"`
	Type             string   `json:"type,omitempty"`
}

type Source struct {
	File     string `json:"file"`
	ChunkID  string `json:"chunk_id"`
	Content  string `json:"content"`
	Position int    `json:"position"`
}

type Quality struct {
	HasSources bool     `json:"has_sources"`
	Score      float64  `json:"score"`
	Warnings   []string `json:"warnings,omitempty"`
}

type ChatResponse struct {
	SessionID string  `json:"session_id,omitempty"`
	Answer    string  `json:"answer"`
	Type      string  `json:"type"`
	Sources   []Source `json:"sources,omitempty"`
	Quality   Quality `json:"quality"`
}

type UploadResponse struct {
	FileID string `json:"file_id"`
	FileName string `json:"file_name"`
	Size int64 `json:"size"`
}
