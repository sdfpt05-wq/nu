package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddTestReleaseToFirmwareReleases0017 migration
var AddTestReleaseToFirmwareReleases0017 = &Migration{
	Name:   "Add test release column to firmware_releases table",
	Number: 17,
	Forwards: func(db *gorm.DB) (err error) {
		// todo make this NOT NULL
		sql := `
		ALTER TABLE "firmware_releases" 
		    ADD COLUMN "test_release_id" INTEGER NULL,
		    ADD COLUMN "is_test" BOOLEAN,
		    ADD COLUMN "test_passed" BOOLEAN,
		    ADD COLUMN "test_device_id" INTEGER NULL,
			ADD CONSTRAINT fk_test_release FOREIGN KEY ("test_release_id") REFERENCES firmware_releases(id),
			ADD CONSTRAINT fk_test_device FOREIGN KEY ("test_device_id") REFERENCES devices(id);
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add test_release to firmware_release table")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddTestReleaseToFirmwareReleases0017)
}
