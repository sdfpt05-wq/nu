package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createRFIDTagsTable0011 Migration
var createRFIDTagsTable0011 = &Migration{
	Number: 11,
	Name:   "create rfid_tags table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE rfid_tags(
				id serial PRIMARY KEY,
				tag TEXT UNIQUE NOT NULL,
				device_id INTEGER NOT NULL,
				active BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone,
				CONSTRAINT device_id_id_fkey FOREIGN KEY(device_id)
				REFERENCES devices (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION
			);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create rfid_tags table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createRFIDTagsTable0011)
}
