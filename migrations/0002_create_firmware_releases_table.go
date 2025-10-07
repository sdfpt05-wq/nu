package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createFirmWareReleasesTable0002 Migration
var createFirmWareReleasesTable0002 = &Migration{
	Number: 2,
	Name:   "create firmware_releases table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE firmware_releases(
				id serial PRIMARY KEY,
				version TEXT UNIQUE NOT NULL,
				file_path TEXT UNIQUE NOT NULL,
				release_type TEXT NOT NULL,
				Error TEXT,
				size INTEGER,
				valid BOOLEAN NOT NULL,
				active BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone
			);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create firmware_releases table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createFirmWareReleasesTable0002)
}
