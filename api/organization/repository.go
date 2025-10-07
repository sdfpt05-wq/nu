package organization

import (
	"azure.com/novek/nu_device_manager/app"
	_db "azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	log "github.com/sirupsen/logrus"
)

type Repository struct {
	DB db.DBInterface
}

func NewRepository(db db.DBInterface) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) Create(organization *models.Organization) (*models.Organization, error) {
	err := r.DB.Debug().Create(organization).Error()
	if err != nil {
		return organization, &app.ServerError{Message: "DB_CREATE_ERR"}
	}
	return organization, nil
}

func (r *Repository) Update(org *models.Organization) (*models.Organization, error) {
	err := r.DB.Debug().Model(org).Updates(*org).Error()
	if err != nil {
		return org, &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return org, nil
}

func (r *Repository) FindByID(ID *uint) (*models.Organization, error) {
	var org models.Organization
	q := models.Organization{Model: models.Model{ID: *ID}}
	err := r.DB.First(&org, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return nil, &app.NotFoundError{Message: "organization with id not found"}
		}
		return nil, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return &org, nil
}

func (r *Repository) Find(uri *string) (orgs []models.Organization, err error) {
	orgs = []models.Organization{}
	filter := models.Organization{}
	q := r.DB.Debug().Order("created_at desc")
	if uri != nil {
		filter.URI = *uri
		// q = q.Where("uri=?", *uri)
	}

	err = q.Find(&orgs, filter).Error()
	if err != nil {
		log.Error(err)
		if _db.IsRecordNotFoundError(err) {
			return []models.Organization{}, nil
		}
		err = &app.ServerError{Message: "DB_QUERY_ERR"}
	}

	return
}

func (r *Repository) FindBy(column, val string) (*models.Organization, error) {
	var org models.Organization
	err := r.DB.Debug().Where("?=?", column, val).First(&org).Error()
	if err != nil {
		if !_db.IsRecordNotFoundError(err) {
			log.Error(err)
			return &org, &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	return &org, nil
}

func (r *Repository) NameExist(name string) error {
	var org models.Organization
	filter := models.Organization{Name: name}
	err := r.DB.Debug().First(&org, filter).Error()
	if err != nil {
		if !_db.IsRecordNotFoundError(err) {
			return &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	} else {
		return &app.ValidationError{Message: "Name already exists"}
	}
	return nil
}
