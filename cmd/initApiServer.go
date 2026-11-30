package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/WelintonJunior/tempogo/controllers"
	infraestructure "github.com/WelintonJunior/tempogo/infraestructure/postgres"
	"github.com/WelintonJunior/tempogo/services"
	"github.com/WelintonJunior/tempogo/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/spf13/cobra"
)

var initApiServerCmd = &cobra.Command{
	Use:   "initApiServer",
	Short: "Inicia o Server",
	Long:  `Inicia o Server.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := utils.LoadEnvMem(); err != nil {
			log.Fatalf("Erro ao carregar variáveis de ambiente: %v", err)
		}

		// db, err := infraestructure.NewSqlDbConnection(infraestructure.GetSqlConfig())
		// if err != nil {
		// 	log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
		// }
		// defer func() {
		// 	dbSQL, _ := db.DB()
		// 	dbSQL.Close()
		// }()

		var wg sync.WaitGroup

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		go InitApiServer(ctx, &wg)

		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig

		log.Println("Encerrando Server...")
		wg.Wait()
	},
}

func InitApiServer(ctx context.Context, wg *sync.WaitGroup) {
	app := fiber.New()

	db, err := infraestructure.NewSqlDbConnection(infraestructure.GetSqlConfig())

	if err != nil {
		log.Fatalf("Erro ao iniciar conexão com banco de dados: %v", err)
	}

	workflowService := services.NewWorkflowService(db)
	workflowController := controllers.NewWorkflowController(workflowService)

	v1 := app.Group("/v1")
	v1.Post("/workflows", workflowController.StartWorkflow())

	if err := app.Listen(":3000"); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}

func init() {
	rootCmd.AddCommand(initApiServerCmd)
}
