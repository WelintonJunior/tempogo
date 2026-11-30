// Package testutil tem ajudantes para testes de integração.
package testutil

import (
	"context"
	"fmt"
	"time"

	infraestructure "github.com/WelintonJunior/tempogo/infraestructure/postgres"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// StartPostgres sobe um container Postgres, aplica o MigrateApply do projeto
// e devolve a conexão e uma função para derrubar o container.
// Requer Docker rodando.
func StartPostgres(ctx context.Context) (*gorm.DB, func(), error) {
	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("tempogo_test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(90*time.Second),
		),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("não consegui subir o Postgres (o Docker está rodando?): %w", err)
	}
	terminate := func() { _ = testcontainers.TerminateContainer(container) }

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("connection string: %w", err)
	}

	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{
		TranslateError: true, // necessário para gorm.ErrDuplicatedKey
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("gorm.Open: %w", err)
	}

	// usa o MESMO serviço de migrate do projeto: se ele quebrar, os testes quebram junto
	migrateSvc, err := infraestructure.NewPostgresMigrateService(db)
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("NewPostgresMigrateService: %w", err)
	}
	if err := migrateSvc.MigrateApply(); err != nil {
		terminate()
		return nil, nil, fmt.Errorf("MigrateApply: %w", err)
	}

	return db, terminate, nil
}
