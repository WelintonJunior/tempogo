package infraestructure

import (
	"errors"

	"github.com/WelintonJunior/tempogo/domain"
	"gorm.io/gorm"
)

type PostgresMigrateService struct {
	db *gorm.DB
}

func NewPostgresMigrateService(db *gorm.DB) (*PostgresMigrateService, error) {
	var service PostgresMigrateService

	if db == nil {
		return nil, errors.New("No gorm db passes")
	}

	service.db = db
	return &service, nil
}

func (s *PostgresMigrateService) MigrateApply() error {
	if err := s.db.AutoMigrate(&domain.Event{}); err != nil {
		return err
	}

	stmts := []string{
		`CREATE OR REPLACE FUNCTION forbid_event_change() RETURNS trigger AS $$
		 BEGIN
		     RAISE EXCEPTION 'eventos são imutáveis';
		 END;
		 $$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS events_immutable ON events`,
		`CREATE TRIGGER events_immutable
		 BEFORE UPDATE OR DELETE ON events
		 FOR EACH ROW EXECUTE FUNCTION forbid_event_change()`,
	}
	for _, q := range stmts {
		if err := s.db.Exec(q).Error; err != nil {
			return err
		}
	}

	return nil
}

func (s *PostgresMigrateService) MigrateRevert() error {
	if err := s.db.Migrator().DropTable(&domain.Event{}); err != nil {
		return err
	}
	return s.db.Exec(`DROP FUNCTION IF EXISTS forbid_event_change()`).Error
}
