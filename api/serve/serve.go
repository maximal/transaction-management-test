package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"maximal/transaction-management/internal/topic"
)

type Paging struct {
	Data     []any  `json:"data"`
	Page     uint16 `json:"page"`
	PerPage  uint16 `json:"per_page"`
	LastPage uint64 `json:"last_page"`
	Total    uint64 `json:"total"`
}

func serve() {
	router := setupRouter()

	log.Fatal(router.Run(":" + strconv.FormatUint(uint64(config.Port), 10)))
}

func getTransactions(c *gin.Context) {
	var input ListTransactionsRequest
	err := c.ShouldBindQuery(&input)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PerPage < 1 {
		input.PerPage = 10
	}

	var rows *sql.Rows
	if input.Type != "" && input.Type != "all" {
		rows, err = database.Query(
			"SELECT count(*) FROM transactions WHERE user_id=$1 AND type=$2",
			input.UserId,
			input.Type,
		)
	} else {
		rows, err = database.Query("SELECT count(*) FROM transactions WHERE user_id=$1", input.UserId)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	rows.Next()
	var count uint64
	err = rows.Scan(&count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	paging := Paging{
		Total:   count,
		Page:    input.Page,
		PerPage: input.PerPage,
	}
	paging.LastPage = uint64(math.Ceil(float64(paging.Total) / float64(input.PerPage)))
	if paging.LastPage < 1 {
		paging.LastPage = 1
	}

	if input.Type != "" && input.Type != "all" {
		rows, err = database.Query(
			"SELECT id, user_id, type, amount, time FROM transactions"+
				" WHERE user_id=$1 AND type=$2 OFFSET $3 LIMIT $4",
			input.UserId,
			input.Type,
			(paging.Page-1)*paging.PerPage,
			paging.PerPage,
		)
	} else {
		rows, err = database.Query(
			"SELECT id, user_id, type, amount, time FROM transactions"+
				" WHERE user_id=$1 OFFSET $2 LIMIT $3",
			input.UserId,
			(paging.Page-1)*paging.PerPage,
			paging.PerPage,
		)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	paging.Data = make([]any, 0, paging.PerPage)
	for rows.Next() {
		var transaction Transaction
		if err := rows.Scan(&transaction.Id, &transaction.UserId, &transaction.Type, &transaction.Amount, &transaction.Time); err == nil {
			paging.Data = append(paging.Data, transaction)
		}
	}

	c.JSON(200, paging)
}

func generateTestTransactions(c *gin.Context) {
	var input GeneratorRequest

	err := c.ShouldBindJSON(&input)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	conn, err := amqp.Dial(fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		config.Rabbit.Username,
		config.Rabbit.Password,
		config.Rabbit.Host,
		config.Rabbit.Port,
	))
	defer conn.Close()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	ch, err := conn.Channel()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	err = ch.ExchangeDeclare(
		"transactions", // name
		"topic",        // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rand := rand.New(rand.NewPCG(1, uint64(time.Now().UnixNano())))
	for range input.Count {
		topicBody := topic.TopicBody{
			UserId: input.UserId,
			Type:   "bet",
			Amount: rand.Int64N(100_000_00),
		}
		if rand.Float32() > 0.5 {
			topicBody.Type = "win"
		}
		body, err := json.MarshalIndent(topicBody, "", "\t")
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		err = ch.PublishWithContext(ctx,
			"transactions", // exchange
			fmt.Sprintf("users.%d.transactions", input.UserId), // routing key
			false, // mandatory
			false, // immediate
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			})
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusAccepted, gin.H{"ok": true})
}
