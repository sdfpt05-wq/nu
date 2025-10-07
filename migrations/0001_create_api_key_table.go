package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// createAPIKeysTable0001 Migration
var createAPIKeysTable0001 = &Migration{
	Number: 1,
	Name:   "create api_keys table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			CREATE TABLE api_keys(
				id serial PRIMARY KEY,
				api_key TEXT UNIQUE NOT NULL,
				auth_level INTEGER NOT NULL,
				valid BOOLEAN NOT NULL,
				active BOOLEAN NOT NULL,
				created_at TIMESTAMP WITH time zone NOT NULL,
				updated_at TIMESTAMP WITH time zone
			);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to create api_keys table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, createAPIKeysTable0001)
}
