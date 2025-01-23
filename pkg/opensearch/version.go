package opensearch

type getDocumentResponse struct {
	Source struct {
		Version int64 `json:"version"`
		Dirty   bool  `json:"dirty"`
	} `json:"_source"` //nolint:tagliatelle
}
