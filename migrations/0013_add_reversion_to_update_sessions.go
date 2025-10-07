package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddReversionToUpdateSessions0013 migration
var AddReversionToUpdateSessions0013 = &Migration{
	Name:   "Add reversion to update sessions",
	Number: 13,
	Forwards: func(db *gorm.DB) (err error) {
		sql := `
			ALTER TABLE "update_sessions" ADD COLUMN "is_reverted" BOOLEAN NOT NULL DEFAULT false;
			ALTER TABLE "update_sessions" ADD COLUMN "is_revert" BOOLEAN NOT NULL DEFAULT false;
			ALTER TABLE "update_sessions" ADD COLUMN "revert_session_id" BIGINT NULL;
			ALTER TABLE "update_sessions" ADD CONSTRAINT fk_reverted_update_session FOREIGN KEY ("revert_session_id") REFERENCES update_sessions(id);
			
			ALTER TABLE "batch_update_sessions" ADD COLUMN "is_reverted" BOOLEAN NOT NULL DEFAULT false;
			ALTER TABLE "batch_update_sessions" ADD COLUMN "is_revert" BOOLEAN NOT NULL DEFAULT false;
			ALTER TABLE "batch_update_sessions" ADD COLUMN "revert_session_id" BIGINT NULL;
			ALTER TABLE "batch_update_sessions" ADD CONSTRAINT fk_reverted_batch_update_session FOREIGN KEY ("revert_session_id") REFERENCES batch_update_sessions(id);
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add reversion columns to update sessions table")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddReversionToUpdateSessions0013)
}
