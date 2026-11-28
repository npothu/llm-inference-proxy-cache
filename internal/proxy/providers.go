package proxy

import (
	"fmt"
	"net/url"
)

func NewProviderMap() (map[string]*url.URL, error) {
	rawProviders := map[string]string{
		"gemini-genlang": "https://generativelanguage.googleapis.com",
		"gemini-vertex":  "https://aiplatform.googleapis.com", // Global / Vertex Express Mode
		"openai":         "https://api.openai.com",
		"anthropic":      "https://api.anthropic.com",
		"mock":           "http://localhost:8081", // dummy llm provider
	}

	providers := make(map[string]*url.URL, len(rawProviders))
	for name, rawUrl := range rawProviders {
		parsed, err := url.Parse((rawUrl))
		if err != nil {
			return nil, fmt.Errorf("Invalid URL format for provider %q: %w", name, err)
		}
		providers[name] = parsed
	}

	return providers, nil
}
