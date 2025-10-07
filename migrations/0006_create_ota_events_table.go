package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createOTAEventsTable0006 Migration
var createOTAEventsTable0006 = &Migration{
	Number: 6,
	Name:   "create ota_events table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE ota_events(
				id serial PRIMARY KEY,
				name TEXT NOT NULL,
				client_id TEXT NOT NULL,
				topic TEXT NOT NULL,
				payload TEXT NOT NULL,
				resolved BOOLEAN NOT NULL,
				expired BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone
			);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create ota_events table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createOTAEventsTable0006)
}
