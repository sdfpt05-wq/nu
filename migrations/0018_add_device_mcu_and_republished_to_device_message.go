package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddDeviceMcuAndRepublishedToDeviceMessage0018 migration
var AddDeviceMcuAndRepublishedToDeviceMessage0018 = &Migration{
	Name:   "Add device_mcu and republished to device_message table",
	Number: 18,
	Forwards: func(db *gorm.DB) (err error) {
		sql := `
		ALTER TABLE "device_messages" 
		    ADD COLUMN "device_mcu" TEXT,
            ADD COLUMN "event_type" TEXT,
		    ADD COLUMN "republished" BOOLEAN;
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add device_mcu and republished to device_message table")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddDeviceMcuAndRepublishedToDeviceMessage0018)
}
