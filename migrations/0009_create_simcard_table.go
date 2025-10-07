package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createSimsTable0009 Migration
var createSimsTable0009 = &Migration{
	Number: 9,
	Name:   "create sims table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE sims(
				id serial PRIMARY KEY,
				device_id INTEGER NOT NULL,
				iccid TEXT UNIQUE NOT NULL,
				imsi TEXT UNIQUE,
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
			return errors.Wrap(err, "Unable to create sims table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createSimsTable0009)
}
