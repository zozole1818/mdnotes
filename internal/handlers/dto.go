package handlers

type QuoteResponse struct {
	Quote string `json:"quote"`
}

type ErrResponse struct {
	Error     string `json:"error"`
	Timestamp string `json:"timestamp"`
}

type NoteDTO struct {
	Name string `json:"name"`
	Text string `json:"text"`
}
