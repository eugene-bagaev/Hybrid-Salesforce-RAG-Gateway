package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/yu/gateway/internal/cache"
	"github.com/yu/gateway/internal/client"
)

type AskRequest struct {
	Query string `json:"query"`
}

type AskResponse struct {
	Answer string `json:"answer"`
	Cached bool   `json:"cached"`
}

type RAGHandler struct {
	cache  cache.Cache
	client *client.RAGClient
}

func NewRAGHandler(c cache.Cache, cl *client.RAGClient) *RAGHandler {
	return &RAGHandler{
		cache:  c,
		client: cl,
	}
}

func (h *RAGHandler) HandleAsk(w http.ResponseWriter, r *http.Request) {
	var req AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Query == "" {
		http.Error(w, "Query is required", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	cacheKey := generateCacheKey(req.Query)

	if cachedAns, err := h.cache.Get(ctx, cacheKey); err == nil {
		respondJSON(w, AskResponse{Answer: cachedAns, Cached: true})
		return
	}

	ans, err := h.client.Ask(ctx, req.Query)
	if err != nil {
		http.Error(w, "Failed to get answer from RAG service", http.StatusInternalServerError)
		return
	}

	_ = h.cache.Set(ctx, cacheKey, ans, 1*time.Hour)

	respondJSON(w, AskResponse{Answer: ans, Cached: false})
}

func generateCacheKey(query string) string {
	hash := sha256.Sum256([]byte(query))
	return fmt.Sprintf("rag_cache:%s", hex.EncodeToString(hash[:]))
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
