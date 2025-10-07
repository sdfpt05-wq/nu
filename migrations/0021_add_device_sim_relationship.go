package migrations

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// addSimRelationshipToDevices0021 Migration
var addSimRelationshipToDevices0021 = &Migration{
	Number: 21,
	Name:   "add sim relationship to devices table",
	Forwards: func(db *gorm.DB) (err error) {
		const sql = `
			-- Add sim_id column to devices table for reverse FK relationship
			ALTER TABLE devices ADD COLUMN sim_id INTEGER;
			
			-- Add foreign key constraint from devices to sims
			ALTER TABLE devices ADD CONSTRAINT devices_sim_id_fkey 
				FOREIGN KEY (sim_id) REFERENCES sims(id) 
				MATCH SIMPLE ON UPDATE NO ACTION ON DELETE SET NULL;
			
			-- Add index for performance on the new foreign key
			CREATE INDEX idx_devices_sim_id ON devices(sim_id);
			
			-- Optional: Update existing records to link devices with their sims
			-- This will link each device to its most recent active SIM
			UPDATE devices 
			SET sim_id = (
				SELECT s.id 
				FROM sims s 
				WHERE s.device_id = devices.id 
				AND s.active = true 
				ORDER BY s.created_at DESC 
				LIMIT 1
			)
			WHERE EXISTS (
				SELECT 1 FROM sims s 
				WHERE s.device_id = devices.id 
				AND s.active = true
			);
		`
		err = db.Exec(sql).Error
		if err != nil {
			return errors.Wrap(err, "Unable to add sim relationship to devices table")
		}
		return err
	},
}

func init() {
	Migrations = append(Migrations, addSimRelationshipToDevices0021)
}
