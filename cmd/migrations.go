package cmd

import (
	"sort"

	"azure.com/novek/nu_device_manager/migrations"
	"azure.com/novek/nu_device_manager/migrations/db"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate Db",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		if dryRun {
			logrus.Info("=== DRY RUN ===")
		}

		sort.Slice(migrations.Migrations, func(i, j int) bool {
			return migrations.Migrations[i].Number < migrations.Migrations[j].Number
		})
		err = godotenv.Load()
		if err != nil {
			logrus.Error(err)
			return
		}
		// get database URI
		dbURI, err := config.Get("DATABASE_URI")
		if err != nil {
			return err
		}
		dbClient, err := db.New(dbURI)
		if err != nil {
			return
		}

		// Make sure Migration table is there
		logrus.Debug("ensuring migrations table is present")
		if err := dbClient.AutoMigrate(&migrations.Migration{}); err != nil {
			logrus.WithError(err).Error("unable to automatically migrate migrations table")
			return err
		}

		var latest migrations.Migration
		if err := dbClient.Order("number desc").First(&latest).Error; err != nil && !db.IsRecordNotFoundError(err) {
			logrus.WithError(err).Error("unable to find latest migration")
			return err
		}

		noMigrationsApplied := latest.Number == 0

		if noMigrationsApplied && len(migrations.Migrations) == 0 {
			logrus.Info("no migrations to apply")
			return nil
		}

		if latest.Number >= migrations.Migrations[len(migrations.Migrations)-1].Number {
			logrus.Info("no migrations to apply")
			return nil
		}

		migrationsNumber := migrations.Migrations[len(migrations.Migrations)-1].Number
		if migrationsNumber <= latest.Number && latest.Number > 0 {
			logrus.Info("no migrations to apply, specified number is less than or equal to latest migration; backwards migrations are not supported")
			return nil
		}

		for _, migration := range migrations.Migrations {
			if migration.Number <= latest.Number {
				continue
			}

			logger := logrus.WithField("migration_number", migration.Number)
			logger.Infof("applying migration %q", migration.Name)

			if dryRun {
				continue
			}

			tx := dbClient.Begin()

			if err := migration.Forwards(tx); err != nil {
				logger.WithError(err).Error("unable to apply migration, rolling back")
				if err := tx.Rollback().Error; err != nil {
					logrus.WithError(err).Error("unable to rollback...")
				}
				break
			}

			if err := tx.Commit().Error; err != nil {
				logger.WithError(err).Error("unable to commit transaction...")
				break
			}

			if err := dbClient.Create(migration).Error; err != nil {
				logger.WithError(err).Error("unable to create migration record")
				break
			}
		}

		return
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)

	migrateCmd.Flags().Int("start", -1, "the migration to run forwards until; if not set, will run all migrations")
	migrateCmd.Flags().Bool("dry-run", false, "print out migrations to be applied without running them")
}
