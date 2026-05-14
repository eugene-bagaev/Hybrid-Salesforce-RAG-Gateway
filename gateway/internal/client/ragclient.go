package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type RAGClient struct {
	baseURL    string
	httpClient *http.Client
}

type RAGRequest struct {
	Query string `json:"query"`
}

type RAGResponse struct {
	Answer string `json:"answer"`
}

func NewRAGClient(baseURL string) *RAGClient {
	return &RAGClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (c *RAGClient) Ask(ctx context.Context, query string) (string, error) {
	reqBody, _ := json.Marshal(RAGRequest{Query: query})

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/ask", c.baseURL), bytes.NewBuffer(reqBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var ragResp RAGResponse
	if err := json.Unmarshal(body, &ragResp); err != nil {
		return "", err
	}

	return ragResp.Answer, nil
}
