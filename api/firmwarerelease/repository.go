package firmwarerelease

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwarerelease"
	_db "azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
)

const releaseExistErrMsg = "Release already exists"

type Repository struct {
	DB db.DBInterface
}

func NewRepository(db db.DBInterface) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) ReleaseExists(req firmwarerelease.FindRelease) error {
	fwRelease := models.FirmwareRelease{}
	q := models.FirmwareRelease{
		FilePath: req.Path,
		Version:  req.Version,
	}
	err := r.DB.Debug().First(&fwRelease, q).Error()
	if err == nil {
		return &app.ValidationError{Message: releaseExistErrMsg}
	}

	if err != nil && !_db.IsRecordNotFoundError(err) {
		// s.Ctx.Logger.Error(err)
		return &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return nil
}

func (r *Repository) FindList() ([]models.FirmwareRelease, error) {
	var releases []models.FirmwareRelease
	err := r.DB.Debug().Order("created_at DESC").Find(&releases).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return releases, nil
		} else {
			// s.Ctx.Logger.Error(err)
			return releases, &app.ServerError{Message: "DB_FETCH_ERR"}
		}
	}

	//@todo add this field to DB
	for i := range releases {

		file, err := os.Open(releases[i].FilePath)
		if err != nil {
			return releases, &app.ServerError{Message: fmt.Sprintf("HASH_COMPUTE_ERR: %s", err.Error())}
		}
		defer file.Close()

		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			return releases, &app.ServerError{Message: fmt.Sprintf("HASH_COMPUTE_ERR: %s", err.Error())}
		}

		releases[i].FileHash = fmt.Sprintf("%x", hash.Sum(nil))
	}
	return releases, nil
}

func (r *Repository) Update(release *models.FirmwareRelease) (*models.FirmwareRelease, error) {
	err := r.DB.Save(release).Error()
	if err != nil {
		return release, &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return release, nil
}

// CreateRelease creates *models.FirmwareRelease
func (r *Repository) CreateRelease(release *models.FirmwareRelease) error {
	err := r.DB.Debug().Create(release).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_ERR"}
	}
	return nil
}

func (r *Repository) FindByID(ID *uint) (*models.FirmwareRelease, error) {
	fw := models.FirmwareRelease{}
	q := models.FirmwareRelease{
		Model: models.Model{ID: *ID},
	}
	err := r.DB.Debug().First(&fw, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return nil, &app.NotFoundError{Message: "release_id not found"}
		}
		return &fw, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return &fw, nil
}

func (r *Repository) FindByVersion(version string) (*models.FirmwareRelease, error) {
	fw := models.FirmwareRelease{}
	err := r.DB.Debug().Where("version=?", version).First(&fw).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			err = &app.NotFoundError{Message: "release with version not found"}
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	if err != nil {
		return nil, err
	}
	return &fw, err
}

func (r *Repository) FindByTestReleaseID(testReleaseID uint) (*models.FirmwareRelease, error) {
	fw := models.FirmwareRelease{}
	resp := r.DB.Debug().Where("test_release_id=?", testReleaseID).First(&fw)
	err := resp.Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			err = &app.NotFoundError{Message: "release with test_release_id not found"}
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	if err != nil {
		return nil, err
	}
	return &fw, err
}
