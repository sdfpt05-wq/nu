package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddMessageDestinationToDeviceMessage0019 migration
var AddMessageDestinationToDeviceMessage0019 = &Migration{
	Name:   "Add message_destination to device_message table",
	Number: 19,
	Forwards: func(db *gorm.DB) (err error) {
		sql := `
		ALTER TABLE "device_messages" 
		    ADD COLUMN "sent_via" TEXT;
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add message destination to device_message table")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddMessageDestinationToDeviceMessage0019)
}
