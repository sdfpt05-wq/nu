package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddErrorToUpdateSessions0014 migration
var AddErrorToUpdateSessions0014 = &Migration{
	Name:   "Add errors column to update sessions",
	Number: 14,
	Forwards: func(db *gorm.DB) (err error) {
		sql := `
			ALTER TABLE "update_sessions" ADD COLUMN "error" BOOLEAN NOT NULL DEFAULT false;
			ALTER TABLE "update_sessions" ADD COLUMN "error_message" TEXT NULL;
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add error columns to update sessions table")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddErrorToUpdateSessions0014)
}
