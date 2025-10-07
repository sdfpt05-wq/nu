package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// AddPersistOptionToOrganizations migration
var AddPersistOptionToOrganizations = &Migration{
	Name:   "Add persist option to organizations",
	Number: 15,
	Forwards: func(db *gorm.DB) (err error) {
		sql := `
			ALTER TABLE "organizations" ADD COLUMN "persist" BOOLEAN NOT NULL DEFAULT false;
		`
		err = db.Exec(sql).Error
		if err != nil {
			err = errors.Wrap(err, "Unable to add persist column to organizations")
		}
		return
	},
}

func init() {
	Migrations = append(Migrations, AddPersistOptionToOrganizations)
}
