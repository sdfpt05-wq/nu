package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createOrganizationsTable0003 Migration
var createOrganizationsTable0003 = &Migration{
	Number: 3,
	Name:   "create organizations table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE organizations(
				id serial PRIMARY KEY,
				name TEXT UNIQUE NOT NULL,
				uri  TEXT NOT NULL,
				active BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone
			);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create organizations table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createOrganizationsTable0003)
}
