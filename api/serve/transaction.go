package main

import "time"

type Transaction struct {
	Id     string    `json:"id"`
	UserId int64     `json:"user_id"`
	Amount int64     `json:"amount"`
	Type   string    `json:"type"`
	Time   time.Time `json:"time"`
}
