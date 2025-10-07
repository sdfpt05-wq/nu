package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createDevicesTable0003 Migration
var createDevicesTable0003 = &Migration{
	Number: 4,
	Name:   "create devices table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE devices(
				id serial PRIMARY KEY,
				uuid TEXT UNIQUE NOT NULL,
				files_path TEXT NOT NULL,
				current_release_id INTEGER,
				organization_id INTEGER,
				active BOOLEAN NOT NULL,
				allow_updates BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone,
				CONSTRAINT current_release_id_id_fkey FOREIGN KEY(current_release_id)
				REFERENCES firmware_releases (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION,
				CONSTRAINT organization_id_id_fkey FOREIGN KEY(organization_id)
				REFERENCES organizations (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION
			);
		`

		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create devices table")
		}

		return err
	},
}

func init() {
	Migrations = append(Migrations, createDevicesTable0003)
}
