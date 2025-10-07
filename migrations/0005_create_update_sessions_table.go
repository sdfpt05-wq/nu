package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createUpdateSessionsTable0004 Migration
var createUpdateSessionsTable0004 = &Migration{
	Number: 5,
	Name:   "create update_sessions table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `

			CREATE TABLE batch_update_sessions(
				id serial PRIMARY KEY,
				target_release_id INTEGER NOT NULL,
				scheduled_at TIMESTAMP WITH time zone NOT NULL,
				expires_at TIMESTAMP WITH time zone NOT NULL,
				active BOOLEAN NOT NULL,
				valid BOOLEAN NOT NULL,
				cancelled BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone,
				CONSTRAINT target_release_id_id_fkey FOREIGN KEY(target_release_id)
				REFERENCES firmware_releases (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION
			);

			CREATE TABLE update_sessions(
				id serial PRIMARY KEY,
				device_id INTEGER NOT NULL,
				image_path TEXT NOT NULL,
				batch_update_id INTEGER,
				current_release_id INTEGER,
				target_release_id INTEGER NOT NULL,
				scheduled_at TIMESTAMP WITH time zone NOT NULL,
				expires_at TIMESTAMP WITH time zone NOT NULL,
				active BOOLEAN NOT NULL,
				valid BOOLEAN NOT NULL,
				cancelled BOOLEAN NOT NULL,
				download_started BOOLEAN NOT NULL,
				download_completed BOOLEAN NOT NULL,
				flash_completed BOOLEAN NOT NULL,
				complete BOOLEAN NOT NULL,
				acknowledged BOOLEAN NOT NULL,
				acknowledged_at TIMESTAMP WITH time zone,
				download_started_at TIMESTAMP WITH time zone,
				download_completed_at TIMESTAMP WITH time zone,
				flash_completed_at TIMESTAMP WITH time zone,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone,
				CONSTRAINT device_id_id_fkey FOREIGN KEY(device_id)
				REFERENCES devices (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION,
				CONSTRAINT batch_update_id_id_fkey FOREIGN KEY(batch_update_id)
				REFERENCES batch_update_sessions (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION,
				CONSTRAINT current_release_id_id_fkey FOREIGN KEY(current_release_id)
				REFERENCES firmware_releases (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION,
				CONSTRAINT target_release_id_id_fkey FOREIGN KEY(target_release_id)
				REFERENCES firmware_releases (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION
			);

			CREATE TABLE download_events(
				id serial PRIMARY KEY,
				session_id INTEGER NOT NULL,
				error TEXT,
				chunk_start INTEGER NOT NULL,
				chunk_end INTEGER NOT NULL,
				chunk_size INTEGER NOT NULL,
				valid BOOLEAN NOT NULL,
				complete BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone,
				CONSTRAINT session_id_id_fkey FOREIGN KEY(session_id)
				REFERENCES update_sessions (id) MATCH SIMPLE
				ON UPDATE NO ACTION ON DELETE NO ACTION
			);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create update_sessions table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createUpdateSessionsTable0004)
}
