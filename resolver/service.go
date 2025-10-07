package resolver

import (
	"fmt"

	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/resolvers/config"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/resolvers/resolver"

	"azure.com/novek/nu_device_manager/interfaces/api/proxy"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"

	"github.com/sirupsen/logrus"
)

type service struct {
	DB       db.DBInterface
	proxySvc proxy.IService
}

func NewService(db db.DBInterface, prx proxy.IService) resolver.IResolver {
	return &service{
		DB:       db,
		proxySvc: prx,
	}
}

func (s *service) Snap(cond config.SQLCondition) (snapshot config.Snapshot, err error) {
	query := s.DB
	condQ, _ := cond.ToSQL()
	switch cond.Entity {
	case "messages":
		query = query.Table("device_messages").Select("uuid as ID")
	default:
		// handle exception
	}
	snapshot.Filters = cond
	snapshot.IDs = make([]config.ID, 0)
	err = query.
		Where(condQ).
		Scan(&snapshot.IDs).Error()
	if err != nil {
		logrus.WithError(err).Errorf("Error querying the database for snapshot")
		return snapshot, err
	}
	return snapshot, nil
}

func (s *service) Resolve(snapshot config.Snapshot) error {
	fmt.Println(snapshot)
	return nil
}
