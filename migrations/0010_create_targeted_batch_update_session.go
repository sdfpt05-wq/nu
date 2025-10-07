package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createTargetedBatchUpdateSession0010 Migration
var createTargetedBatchUpdateSession0010 = &Migration{
	Number: 10,
	Name:   "Create targeted batch update session table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE targeted_batch_update_sessions (
				id serial PRIMARY KEY,
				title TEXT NOT NULL,
				description TEXT NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone
			);


			CREATE TABLE organization_sessions (
				organization_id INTEGER NOT NULL,
				targeted_batch_update_session_id INTEGER NOT NULL,

				CONSTRAINT organization_id_fkey FOREIGN KEY(organization_id)
				REFERENCES organizations (id) MATCH SIMPLE
				ON UPDATE CASCADE ON DELETE RESTRICT,

				CONSTRAINT targeted_batch_update_session_id_fkey FOREIGN KEY(targeted_batch_update_session_id)
				REFERENCES targeted_batch_update_sessions (id) MATCH SIMPLE
				ON UPDATE CASCADE ON DELETE CASCADE
			);


			ALTER TABLE batch_update_sessions ADD COLUMN targeted_session_id INTEGER DEFAULT NULL;
			ALTER TABLE batch_update_sessions ADD CONSTRAINT targeted_session_id_fkey FOREIGN KEY(targeted_session_id)
			REFERENCES targeted_batch_update_sessions (id) MATCH SIMPLE
			ON UPDATE CASCADE ON DELETE CASCADE;
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable add table batch update sessions")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createTargetedBatchUpdateSession0010)
}
