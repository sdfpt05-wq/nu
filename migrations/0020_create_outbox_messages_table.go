package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createOutboxMessagesTable0020 Migration
var createOutboxMessagesTable0020 = &Migration{
	Number: 20,
	Name:   "create outbox messages table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE outbox_messages(
				uuid TEXT PRIMARY KEY,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone,
				device_id INTEGER,
				device_mcu TEXT NOT NULL,
				message TEXT NOT NULL,
				published BOOLEAN NOT NULL,
				published_at TIMESTAMP WITH time zone,
				republished BOOLEAN NOT NULL,
				error BOOLEAN NOT NULL,
				error_message TEXT,
				sent_via TEXT,
				CONSTRAINT device_id_fkey FOREIGN KEY(device_id)
				REFERENCES devices (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION
			);
		`

		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create outbox messages table")
		}

		return err
	},
}

func init() {
	Migrations = append(Migrations, createOutboxMessagesTable0020)
}
