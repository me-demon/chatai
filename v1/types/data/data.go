package data

type DbType string

const (
	DbTypeMySQL    DbType = "mysql"
	DbTypePostgres DbType = "postgres"
	DbTypeSqlite   DbType = "sqlite"
)

type DbConfig struct {
	Type     DbType
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}
