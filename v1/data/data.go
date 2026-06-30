package data

import (
	dataV1 "github.com/me-demon/chatai/internal/data"
	dataTypes "github.com/me-demon/chatai/v1/types/data"
)

var dataData = dataV1.NewData(nil)

func NewData(cfg dataTypes.DbConfig) {
	switch cfg.Type {
	case dataTypes.DbTypeMySQL:
		dataData = dataV1.NewMySqlData(&cfg)
	case dataTypes.DbTypePostgres:
		dataData = dataV1.NewPostgresData(&cfg)
	case dataTypes.DbTypeSqlite:
		dataData = dataV1.NewSqliteData(&cfg)
	}
}
