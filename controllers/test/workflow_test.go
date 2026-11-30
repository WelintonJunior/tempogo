package controllers_test

// Testes de integração do endpoint POST /v1/workflows (HTTP de verdade, banco de verdade).
//
// Pré-requisito: Docker rodando.
// Rodar: go test ./controllers/test/ -v

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/WelintonJunior/tempogo/controllers"
	"github.com/WelintonJunior/tempogo/services"
	"github.com/WelintonJunior/tempogo/testutil"
	"github.com/gofiber/fiber/v3"
)

var app *fiber.App

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	db, terminate, err := testutil.StartPostgres(context.Background())
	if err != nil {
		log.Print(err)
		return 1
	}
	defer terminate()

	controller := controllers.NewWorkflowController(services.NewWorkflowService(db))
	app = fiber.New()
	app.Post("/v1/workflows", controller.StartWorkflow())

	return m.Run()
}

// ---------- helpers ----------

var keySeq atomic.Int64

func uniqueKey(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, keySeq.Add(1))
}

type okResponse struct {
	WorkflowID  int64   `json:"workflow_id"`
	WorkflowKey *string `json:"workflow_key"`
	Status      string  `json:"status"`
}

type errResponse struct {
	Error struct {
		Code       string `json:"code"`
		Message    string `json:"message"`
		WorkflowID int64  `json:"workflow_id"`
		Fields     []struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"fields"`
	} `json:"error"`
}

// post envia o corpo para o endpoint e devolve o status e o corpo da resposta.
func post(t *testing.T, body string) (int, []byte) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/v1/workflows", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, data
}

// ---------- testes ----------

func TestStartWorkflow_201(t *testing.T) {
	key := uniqueKey("pedido")
	body := fmt.Sprintf(`{"workflow_type":"PedidoWorkflow","workflow_key":%q,"input":{"pedido_id":"123","valor":100}}`, key)

	status, data := post(t, body)
	if status != http.StatusCreated {
		t.Fatalf("esperava 201, got %d: %s", status, data)
	}

	var resp okResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.WorkflowID == 0 || resp.Status != "running" || resp.WorkflowKey == nil || *resp.WorkflowKey != key {
		t.Fatalf("resposta inesperada: %s", data)
	}
}

func TestStartWorkflow_201_SemChaveESemInput(t *testing.T) {
	status, data := post(t, `{"workflow_type":"PedidoWorkflow"}`)
	if status != http.StatusCreated {
		t.Fatalf("esperava 201, got %d: %s", status, data)
	}
}

func TestStartWorkflow_400_CamposInvalidos(t *testing.T) {
	status, data := post(t, `{"workflow_key":"x","input":{"a":1}}`) // falta workflow_type
	if status != http.StatusBadRequest {
		t.Fatalf("esperava 400, got %d: %s", status, data)
	}

	var resp errResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error.Code != "validation_error" {
		t.Fatalf("esperava code validation_error, got %q", resp.Error.Code)
	}
	if len(resp.Error.Fields) != 1 || resp.Error.Fields[0].Field != "workflow_type" {
		t.Fatalf("esperava erro no campo workflow_type, got %+v", resp.Error.Fields)
	}
}

func TestStartWorkflow_400_CorpoNaoEJSON(t *testing.T) {
	status, data := post(t, `isto não é json`)
	if status != http.StatusBadRequest {
		t.Fatalf("esperava 400, got %d: %s", status, data)
	}

	var resp errResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error.Code != "invalid_body" {
		t.Fatalf("esperava code invalid_body, got %q", resp.Error.Code)
	}
}

func TestStartWorkflow_409_ChaveEmExecucao(t *testing.T) {
	body := fmt.Sprintf(`{"workflow_type":"PedidoWorkflow","workflow_key":%q}`, uniqueKey("conflito"))

	status, data := post(t, body)
	if status != http.StatusCreated {
		t.Fatalf("a primeira chamada deveria dar 201, got %d: %s", status, data)
	}
	var first okResponse
	if err := json.Unmarshal(data, &first); err != nil {
		t.Fatal(err)
	}

	status, data = post(t, body)
	if status != http.StatusConflict {
		t.Fatalf("a segunda chamada deveria dar 409, got %d: %s", status, data)
	}

	var resp errResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error.Code != "workflow_already_running" || resp.Error.WorkflowID != first.WorkflowID {
		t.Fatalf("resposta inesperada: %s", data)
	}
}
