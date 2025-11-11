package main

type ListTransactionsRequest struct {
	UserId  int64  `form:"user_id"  json:"user_id"  binding:"required,numeric,min=1"`
	Type    string `form:"type"     json:"type"     binding:"omitempty,oneof=bet win all"`
	Page    uint16 `form:"page"     json:"page"     binding:"numeric,min=0"`
	PerPage uint16 `form:"per_page" json:"per_page" binding:"numeric,min=0,max=1000"`
}

type GeneratorRequest struct {
	UserId int64 `form:"user_id" json:"user_id" binding:"required,numeric,min=1"`
	Count  int64 `form:"count"   json:"count"   binding:"required,numeric,min=1,max=100"`
}
