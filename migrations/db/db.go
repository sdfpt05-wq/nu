package db

import (
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database service
type Database struct {
	*gorm.DB
}

// New Creates Database
func New(dbURL string) (db *Database, err error) {
	logrus.Info("Opening database conn")

	newLogger := logger.New(
		logrus.StandardLogger(),
		logger.Config{
			SlowThreshold: time.Second, // Slow SQL threshold
			LogLevel:      logger.Info, // Log level
			Colorful:      true,        // Disable color
		},
	)

	dbc, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{Logger: newLogger})
	if err != nil {
		logrus.Errorf("Unable to open db conn on %s", dbURL)
		return
	}
	logrus.Info("Database connected")
	db = &Database{dbc}
	return db, err
}

// IsRecordNotFoundError db.IsRecordNotFoundError wrapper
func IsRecordNotFoundError(err error) (ok bool) {
	if err == nil {
		return false
	}

	return err.Error() == gorm.ErrRecordNotFound.Error()
}
