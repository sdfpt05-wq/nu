package database

import (
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
)

const (
	MaxOpenConnections      = 100
	MaxIdleConnections      = 5
	ConnectionMaxLifeTime   = 300
	DbDebug                 = "DATABASE_DEBUG"
	DbMaxConnections        = "DB_MAX_CONNECTIONS"
	DbName                  = "DB_NAME"
	DbMaxIdleConnections    = "DB_MAX_IDLE_CONNECTIONS"
	DbUser                  = "DB_USER"
	DbPort                  = "DB_PORT"
	DbHost                  = "DB_HOST"
	DbPassWord              = "DB_PASSWORD"
	DbMaxConnectionLifeTime = "DB_CONNECTION_MAX_LIFETIME"
	DbSSLMode               = "DB_SSL_MODE"
)

func NewDBConnection() db.DBInterface {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
	host, err := config.Get(DbHost)
	if err != nil {
		log.Fatal("Cannot connect to DB: ", err.Error())
	}

	port, err := config.Get(DbPort)
	if err != nil {
		log.Fatal("Cannot connect to DB: ", err.Error())
	}

	user, err := config.Get(DbUser)
	if err != nil {
		log.Fatal("Cannot connect to DB: ", err.Error())
	}

	password, err := config.Get(DbPassWord)
	if err != nil {
		log.Fatal("Cannot connect to DB: ", err.Error())
	}

	dbname, err := config.Get(DbName)
	if err != nil {
		log.Fatal("Cannot connect to DB: ", err.Error())
	}

	maxOpenConnections, err := config.GetAsInt(DbMaxConnections)
	if err != nil {
		maxOpenConnections = MaxOpenConnections
	}

	maxIdleConnections, err := config.GetAsInt(DbMaxIdleConnections)
	if err != nil {
		maxIdleConnections = MaxIdleConnections
	}

	connMaxLifeTime, err := config.GetAsInt(DbMaxConnectionLifeTime)
	if err != nil {
		connMaxLifeTime = ConnectionMaxLifeTime
	}

	debug := config.GetAsBooleanOrDefault(DbDebug, false)

	params := db.NewParams(host, port, user, password, dbname, debug, maxOpenConnections, maxIdleConnections, connMaxLifeTime)

	sslMode, err := config.Get(DbSSLMode)
	if err != nil {
		sslMode = "disable"
	}
	params.SSLMode = sslMode
	dbConn, _ := db.NewDB(params)

	return dbConn
}
