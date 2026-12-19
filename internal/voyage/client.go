package voyage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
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
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

type Vector []float32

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

func (c *Client) EmbedQuery(ctx context.Context, text string) (Vector, error) {
	return c.embed(ctx, []string{text}, inputQuery)
}

func (c *Client) embed(ctx context.Context, texts []string, t inputType) (Vector, error) {
	if len(texts) == 0 {
		return Vector{}, fmt.Errorf("Empty text in embed")
	}

	body, err := json.Marshal(embedRequest{
		Input:           texts,
		Model:           c.model,
		InputType:       t,
		OutputDimension: c.dims,
		Truncation:      false,
	})

	if err != nil {
		return Vector{}, fmt.Errorf("incorrect body values passed to client: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+embeddingsPath, bytes.NewReader(body))

	if err != nil {
		return Vector{}, fmt.Errorf("incorrect request values passed to client: %w", err)
	}
	request.Header.Add("Authorization", "Bearer "+c.apiKey)
	request.Header.Add("Content-Type", "application/json")

	response, err := c.client.Do(request)
	if err != nil {
		return Vector{}, fmt.Errorf("voyage error on send request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return Vector{}, fmt.Errorf("unexpected status: %w", response.Status)
	}

	var decodedResponse embedResponse
	json.NewDecoder(response.Body).Decode(&decodedResponse)

	fmt.Printf("%+v\n", decodedResponse)

	return decodedResponse.Data[0].Embedding, nil
}
