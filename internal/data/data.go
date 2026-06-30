package data

import (
	"github.com/me-demon/chatai/internal/data/ent"
	dataTypes "github.com/me-demon/chatai/v1/types/data"
)

type data struct {
	client *ent.Client
}

func NewData(client *ent.Client) *data {
	return &data{
		client: client,
	}
}
func NewMySqlData(cfg *dataTypes.DbConfig) *data {
	return &data{}
}
func NewPostgresData(cfg *dataTypes.DbConfig) *data {
	return &data{}
}
func NewSqliteData(cfg *dataTypes.DbConfig) *data {

	return &data{}
}
