package main

import (
	"log"
	"strings"

	"github.com/oklog/ulid/v2"
	"maximal/transaction-management/internal/topic"
)

func processBody(body topic.TopicBody) {
	log.Printf("Received body for user #%d: %s %d", body.UserId, body.Type, body.Amount)
	result, err := database.Exec(
		"INSERT INTO transactions(id, user_id, type, amount, time) VALUES($1, $2, $3, $4, now())",
		strings.ToLower(ulid.Make().String()),
		body.UserId,
		body.Type,
		body.Amount,
	)
	if err != nil {
		log.Println(err)
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		log.Println(err)
		return
	}
	log.Printf("Inserted rows %d", affected)
}
