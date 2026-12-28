package config

type Claude struct {
	APIKey    string
	Model     string
	MaxTokens int64
}

func loadClaude(e *env) Claude {
	return Claude{
		APIKey:    e.required("ANTHROPIC_API_KEY"),
		Model:     e.str("CLAUDE_MODEL", "claude-sonnet-5-5"),
		MaxTokens: int64(e.intRange("MAX_TOKENS", 800, 100, 1200)),
	}
}
