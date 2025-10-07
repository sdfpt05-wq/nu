package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddProductToTargetedSession00012 migration
var AddProductToTargetedSession00012 = &Migration{
	Name:   "Add product to  table",
	Number: 12,
	Forwards: func(db *gorm.DB) (err error) {
		// todo make this NOT NULL
		sql := `
		ALTER TABLE "targeted_batch_update_sessions" ADD COLUMN "product" TEXT NOT NULL DEFAULT '';
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add col product to targeted_batch_update_sessions table")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddProductToTargetedSession00012)
}
