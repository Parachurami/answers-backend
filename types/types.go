package types

import "time"

type SubmitQuestionParams struct {
	Recipient string `json:"reciepient"`
	Content   string `json:"content"`
}

type Question struct {
	id        string
	Recipient string
	Content   string
	CreatedAt time.Time
}
