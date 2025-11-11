package topic

type TopicBody struct {
	UserId int64  `json:"user_id"`
	Type   string `json:"type"`
	Amount int64  `json:"amount"`
}
