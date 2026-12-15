package usage

type Reading struct {
	Provider string `json:"provider"`
	Source   string `json:"source"`
	Tokens   int64  `json:"tokens"`
	Percent  int    `json:"percent"`
	Known    bool   `json:"known"`
	Off      bool   `json:"off"`
}

type claudeTokens struct {
	Input         int64 `json:"input_tokens"`
	Output        int64 `json:"output_tokens"`
	CacheCreation int64 `json:"cache_creation_input_tokens"`
	CacheRead     int64 `json:"cache_read_input_tokens"`
}

type geminiMeta struct {
	Prompt     int64 `json:"promptTokenCount"`
	Candidates int64 `json:"candidatesTokenCount"`
	Total      int64 `json:"totalTokenCount"`
}
