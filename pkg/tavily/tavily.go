package tavily

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const defaultBaseURL = "https://api.tavily.com/search"

// Client is a minimal Tavily API client
type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

// Result represents a single Tavily search result
type Result struct {
	Title   string  `json:"title"`
	URL     string  `json:"url"`
	Content string  `json:"content"`
	Score   float64 `json:"score"`
}

type searchRequest struct {
	APIKey         string   `json:"api_key"`
	Query          string   `json:"query"`
	SearchDepth    string   `json:"search_depth,omitempty"`
	IncludeDomains []string `json:"include_domains,omitempty"`
	ExcludeDomains []string `json:"exclude_domains,omitempty"`
	MaxResults     int      `json:"max_results,omitempty"`
	IncludeAnswer  bool     `json:"include_answer,omitempty"`
	IncludeImages  bool     `json:"include_images,omitempty"`
	IncludeRaw     bool     `json:"include_raw_content,omitempty"`
}

type searchResponse struct {
	Answer  string   `json:"answer"`
	Results []Result `json:"results"`
}

// NewClientFromSetting creates a client from key
func NewClientFromSetting(apiKey string) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("missing tavily api key")
	}
	return &Client{
		APIKey:     apiKey,
		BaseURL:    defaultBaseURL,
		HTTPClient: &http.Client{Timeout: 40 * time.Second},
	}, nil
}

// SearchSite performs a search restricted to a single domain
func (c *Client) SearchSite(query, domain string, maxResults int) ([]Result, error) {
	if c.APIKey == "" {
		return nil, errors.New("empty api key")
	}
	if maxResults <= 0 {
		maxResults = 5
	}
	payload := searchRequest{
		APIKey:         c.APIKey,
		Query:          query,
		SearchDepth:    "advanced",
		IncludeDomains: []string{domain},
		MaxResults:     maxResults,
		IncludeAnswer:  false,
		IncludeImages:  false,
		IncludeRaw:     false,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", c.BaseURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("tavily api error: status %d", resp.StatusCode)
	}
	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, err
	}
	return sr.Results, nil
}

// BuildMarkdown aggregates results per site into a markdown string
func BuildMarkdown(query string, siteToResults map[string][]Result) string {
	md := fmt.Sprintf("# 🔎 基于Tavily的目的地研究\n\n**检索意图摘要**: %s\n\n", query)
	for site, results := range siteToResults {
		md += fmt.Sprintf("## 来源：%s\n", site)
		if len(results) == 0 {
			md += "- 无结果\n\n"
			continue
		}
		for _, r := range results {
			snippet := r.Content
			if len(snippet) > 160 {
				snippet = snippet[:160] + "..."
			}
			md += fmt.Sprintf("- [%s](%s)\n  - %s\n", r.Title, r.URL, snippet)
		}
		md += "\n"
	}
	md += "\n> 注：以上为自动检索聚合结果，可能包含部分不准确内容，请结合实际核验。\n"
	return md
}
