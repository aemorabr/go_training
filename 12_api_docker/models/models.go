package models

type Msg struct {
	Message string `json:"message"`
}

type StoredMsg struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}
