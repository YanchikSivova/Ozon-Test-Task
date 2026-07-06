package dto

type CreateShortURLResponse struct {
	ShortURL string `json:"short_url"`
}

type GetOriginalResponse struct {
	URL string `json:"url"`
}
