package voyage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/EvtushenkoN/golang-demo/internal/knowledge"
)

const embeddingsPath = "/v1/embeddings"

type inputType string

const (
	inputDocument inputType = "document"
	inputQuery    inputType = "query"
)
const (
	defaultBaseURL = "https://ai.mongodb.com"
	defaultModel   = "voyage-4"
	defaultDims    = 1024
	defaultTimeout = 30 * time.Second
)

type Config struct {
	BaseURL string
	Dims    int
	Model   string
	Timeout time.Duration
}

type Client struct {
	client  *http.Client
	baseURL string
	model   string
	apiKey  string
	dims    int
}

type embedRequest struct {
	Input           []string  `json:"input"`
	Model           string    `json:"model"`
	InputType       inputType `json:"input_type"`
	OutputDimension int       `json:"output_dimension"`
	Truncation      bool      `json:"truncation"` // always false
}

type embedResponse struct {
	Data []struct {
		Embedding knowledge.Vector `json:"embedding"`
		Index     int              `json:"index"`
	} `json:"data"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

func NewClient(apiKey string, cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}

	client := &http.Client{
		Timeout: cfg.Timeout,
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}

	if cfg.Dims == 0 {
		cfg.Dims = defaultDims
	}

	if cfg.Model == "" {
		cfg.Model = defaultModel
	}

	return &Client{
		baseURL: cfg.BaseURL,
		dims:    cfg.Dims,
		model:   cfg.Model,
		apiKey:  apiKey,
		client:  client,
	}
}

func (c *Client) EmbedDocuments(ctx context.Context, texts []string) ([]knowledge.Vector, error) {
	vectors, err := c.embed(ctx, texts, inputQuery)
	if err != nil {
		return []knowledge.Vector{}, err
	}
	if len(vectors) == 0 {
		return []knowledge.Vector{}, fmt.Errorf("no embed vectors returned")
	}

	return vectors, err
}

func (c *Client) EmbedQuery(ctx context.Context, text string) (knowledge.Vector, error) {
	vectors, err := c.embed(ctx, []string{text}, inputQuery)
	if err != nil {
		return knowledge.Vector{}, err
	}
	if len(vectors) == 0 {
		return knowledge.Vector{}, fmt.Errorf("no embed vectors returned")
	}

	return vectors[0], err
}

func (c *Client) embed(ctx context.Context, texts []string, t inputType) ([]knowledge.Vector, error) {
	if len(texts) == 0 {
		return []knowledge.Vector{}, fmt.Errorf("Empty text in embed")
	}

	body, err := json.Marshal(embedRequest{
		Input:           texts,
		Model:           c.model,
		InputType:       t,
		OutputDimension: c.dims,
		Truncation:      false,
	})

	if err != nil {
		return []knowledge.Vector{}, fmt.Errorf("incorrect body values passed to client: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+embeddingsPath, bytes.NewReader(body))

	if err != nil {
		return []knowledge.Vector{}, fmt.Errorf("incorrect request values passed to client: %w", err)
	}
	request.Header.Add("Authorization", "Bearer "+c.apiKey)
	request.Header.Add("Content-Type", "application/json")

	response, err := c.client.Do(request)
	if err != nil {
		return []knowledge.Vector{}, fmt.Errorf("voyage error on send request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		fmt.Printf("Reques: %v", request)
		return []knowledge.Vector{}, fmt.Errorf("unexpected status: %s body: ", response.Status)
	}

	var decodedResponse embedResponse
	json.NewDecoder(response.Body).Decode(&decodedResponse)

	vectors := make([]knowledge.Vector, len(decodedResponse.Data))
	for i, v := range decodedResponse.Data {
		vectors[i] = v.Embedding
	}
	return vectors, nil
}

func (c *Client) Model() string { return c.model }

func (c *Client) Dims() int { return c.dims }
