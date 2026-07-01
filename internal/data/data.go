package data

import (
	dataTypes "github.com/me-demon/chatai/v1/types/data"
)

type data struct {
}

func NewData(cfg *dataTypes.DbConfig) *data {
	switch cfg.Type {
	case dataTypes.DbTypeMySQL:
		return newMySqlData(cfg)
	case dataTypes.DbTypePostgres:
		return newPostgresData(cfg)
	case dataTypes.DbTypeSqlite:
		return newSqliteData(cfg)
	}
	return nil
}
func newMySqlData(cfg *dataTypes.DbConfig) *data {
	return &data{}
}
func newPostgresData(cfg *dataTypes.DbConfig) *data {
	return &data{}
}
func newSqliteData(cfg *dataTypes.DbConfig) *data {
	return &data{}
}
