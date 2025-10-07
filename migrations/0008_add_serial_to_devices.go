package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddSerialToDevices0008 migration
var AddSerialToDevices0008 = &Migration{
	Name:   "Add serial to devices table",
	Number: 8,
	Forwards: func(db *gorm.DB) (err error) {
		// todo make this NOT NULL
		sql := `
		ALTER TABLE "devices" ADD COLUMN "serial" TEXT UNIQUE;
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add col serial to devices table")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddSerialToDevices0008)
}
