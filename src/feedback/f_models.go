package feedback

import "time"

type feedback struct {
	Id        uint      `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}
