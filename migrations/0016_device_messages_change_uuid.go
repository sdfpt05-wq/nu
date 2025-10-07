package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// modifyDeviceMessagesTable0016 Migration
var modifyDeviceMessagesTable0016 = &Migration{
	Number: 16,
	Name:   "modify device_messages table to uuid",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

		CREATE TABLE  IF NOT EXISTS device_messages (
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

		ALTER TABLE device_messages ADD COLUMN uuid UUID DEFAULT (uuid_generate_v4());
		ALTER TABLE device_messages DROP CONSTRAINT device_messages_pkey;
		ALTER TABLE device_messages ADD CONSTRAINT device_messages_pkey PRIMARY KEY (uuid);

		ALTER TABLE device_messages RENAME COLUMN id TO prev_id;
		ALTER TABLE device_messages ALTER COLUMN prev_id DROP DEFAULT;
		ALTER TABLE device_messages ALTER COLUMN prev_id DROP NOT NULL;

		CREATE INDEX idx_device_messages_created_at ON device_messages USING brin (created_at);
		CREATE INDEX idx_device_messages_published_at ON device_messages USING brin (published_at);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create create device_messages device_file_uploads table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, modifyDeviceMessagesTable0016)
}
