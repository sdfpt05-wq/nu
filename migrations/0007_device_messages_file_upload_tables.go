package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createDevicesEventsTables0007 Migration
var createDevicesEventsTables0007 = &Migration{
	Number: 7,
	Name:   "create device_messages device_file_uploads table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
		CREATE TABLE device_messages(
			id serial PRIMARY KEY,
			device_id INTEGER NOT NULL,
			message TEXT NOT NULL,
			published_at TIMESTAMP WITH time zone,
			published BOOLEAN NOT NULL,
			error BOOLEAN NOT NULL,
			error_message TEXT,
			created_at TIMESTAMP WITH time zone NOT NULL,
			updated_at TIMESTAMP WITH time zone,
			CONSTRAINT device_id_id_fkey FOREIGN KEY(device_id)
			REFERENCES devices (id) MATCH SIMPLE
			ON UPDATE NO ACTION ON DELETE NO ACTION
		);

		CREATE TABLE device_file_uploads(
			id serial PRIMARY KEY,
			device_id INTEGER NOT NULL,
			type TEXT NOT NULL,
			size INTEGER NOT NULL,
			file_path TEXT NOT NULL,
			device_upload_uid TEXT UNIQUE NOT NULL,
			cloud_upload_uid TEXT,
			device_upload_complete BOOLEAN NOT NULL,
			cloud_upload_complete BOOLEAN NOT NULL,
			device_upload_completed_at TIMESTAMP WITH time zone,
			cloud_upload_completed_at TIMESTAMP WITH time zone,
			error BOOLEAN NOT NULL,
			error_message TEXT,
			created_at TIMESTAMP WITH time zone NOT NULL,
			updated_at TIMESTAMP WITH time zone,
			CONSTRAINT device_id_id_fkey FOREIGN KEY(device_id)
			REFERENCES devices (id) MATCH SIMPLE
			ON UPDATE NO ACTION ON DELETE NO ACTION
		);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create create device_messages device_file_uploads table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createDevicesEventsTables0007)
}
