package services_test

// Testes de integração do WorkflowService com um Postgres real (testcontainers-go).
//
// Pré-requisito: Docker rodando.
// Rodar: go test ./services/test/ -v

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/WelintonJunior/tempogo/domain"
	"github.com/WelintonJunior/tempogo/services"
	"github.com/WelintonJunior/tempogo/testutil"
	"gorm.io/gorm"
)

var testDB *gorm.DB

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

	testDB = db
	return m.Run()
}

// ---------- helpers ----------

var keySeq atomic.Int64

// uniqueKey evita que um teste esbarre na chave de outro (o banco é compartilhado no pacote).
func uniqueKey(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, keySeq.Add(1))
}

// jsonEqual compara o CONTEÚDO de dois JSONs. O Postgres (jsonb) reordena chaves e
// muda espaços, então comparar como texto falharia.
func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("JSON inválido: %s", a)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("JSON inválido: %s", b)
	}
	return reflect.DeepEqual(x, y)
}

func countWorkflows(t *testing.T, where string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := testDB.Model(&domain.Workflow{}).Where(where, args...).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// ---------- testes ----------

// Critério: gera o evento WorkflowStarted e agenda a primeira tarefa.
func TestStart_CriaWorkflowEventoETarefa(t *testing.T) {
	svc := services.NewWorkflowService(testDB)
	key := uniqueKey("pedido")
	input := json.RawMessage(`{"pedido_id":"123","valor":100}`)

	wf, err := svc.Start(context.Background(), services.StartWorkflowInput{
		WorkflowType: "PedidoWorkflow",
		WorkflowKey:  key,
		Input:        input,
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if wf.ID == 0 || wf.Status != domain.WorkflowStatusRunning {
		t.Fatalf("workflow inesperado: %+v", wf)
	}

	// o evento 1 é WorkflowStarted, com tipo, chave e input
	var events []domain.Event
	if err := testDB.Where("workflow_id = ?", wf.ID).Order("id").Find(&events).Error; err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].ID != 1 || events[0].Type != domain.WorkflowStarted {
		t.Fatalf("esperava 1 evento WorkflowStarted com ID 1, got %+v", events)
	}

	var payload domain.WorkflowStartedPayload
	if err := events[0].Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.WorkflowType != "PedidoWorkflow" || payload.WorkflowKey != key {
		t.Fatalf("payload inesperado: %+v", payload)
	}
	if !jsonEqual(t, payload.Input, input) {
		t.Fatalf("input mudou: got %s, want %s", payload.Input, input)
	}

	// há uma tarefa pendente na fila padrão
	var tasks []domain.Task
	if err := testDB.Where("workflow_id = ?", wf.ID).Find(&tasks).Error; err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("esperava 1 tarefa, got %+v", tasks)
	}
	if tasks[0].Queue != domain.DefaultQueue || tasks[0].Status != domain.TaskPending || tasks[0].Kind != domain.TaskKindWorkflow {
		t.Fatalf("tarefa inesperada: %+v", tasks[0])
	}
}

// Critério: se o ID (chave) já existe e está em execução, retorna conflito.
func TestStart_ChaveEmExecucaoRetornaConflito(t *testing.T) {
	svc := services.NewWorkflowService(testDB)
	ctx := context.Background()
	in := services.StartWorkflowInput{WorkflowType: "PedidoWorkflow", WorkflowKey: uniqueKey("pedido")}

	first, err := svc.Start(ctx, in)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.Start(ctx, in)
	var running *services.AlreadyRunningError
	if !errors.As(err, &running) {
		t.Fatalf("esperava *AlreadyRunningError, got %v", err)
	}
	if running.WorkflowID != first.ID {
		t.Fatalf("o conflito deveria apontar para o workflow %d, got %d", first.ID, running.WorkflowID)
	}

	// a segunda tentativa foi desfeita por completo: continua só 1 workflow com essa chave
	if n := countWorkflows(t, "workflow_key = ?", in.WorkflowKey); n != 1 {
		t.Fatalf("esperava 1 workflow com a chave, got %d", n)
	}
}

// Prova de que a idempotência vale mesmo com requisições simultâneas
// (quem garante é o índice único parcial do banco).
func TestStart_ChaveRepetidaSimultanea(t *testing.T) {
	svc := services.NewWorkflowService(testDB)
	ctx := context.Background()
	in := services.StartWorkflowInput{WorkflowType: "PedidoWorkflow", WorkflowKey: uniqueKey("simultaneo")}

	const clientes = 10
	start := make(chan struct{})
	results := make(chan error, clientes)
	var wg sync.WaitGroup

	for i := 0; i < clientes; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // todos largam juntos
			_, err := svc.Start(ctx, in)
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	var ok, conflitos int
	for err := range results {
		var running *services.AlreadyRunningError
		switch {
		case err == nil:
			ok++
		case errors.As(err, &running):
			conflitos++
		default:
			t.Fatalf("erro inesperado: %v", err)
		}
	}

	if ok != 1 || conflitos != clientes-1 {
		t.Fatalf("esperava 1 sucesso e %d conflitos, got %d e %d", clientes-1, ok, conflitos)
	}
	if n := countWorkflows(t, "workflow_key = ?", in.WorkflowKey); n != 1 {
		t.Fatalf("esperava 1 workflow com a chave, got %d", n)
	}
}

// Workflow que já terminou libera a chave.
func TestStart_ChaveLiberadaQuandoWorkflowTermina(t *testing.T) {
	svc := services.NewWorkflowService(testDB)
	ctx := context.Background()
	in := services.StartWorkflowInput{WorkflowType: "PedidoWorkflow", WorkflowKey: uniqueKey("reuso")}

	first, err := svc.Start(ctx, in)
	if err != nil {
		t.Fatal(err)
	}

	err = testDB.Model(&domain.Workflow{}).Where("id = ?", first.ID).
		Update("status", domain.WorkflowStatusCompleted).Error
	if err != nil {
		t.Fatal(err)
	}

	second, err := svc.Start(ctx, in)
	if err != nil {
		t.Fatalf("a chave deveria estar livre, got %v", err)
	}
	if second.ID == first.ID {
		t.Fatal("deveria ser um workflow novo")
	}
}

// A chave é opcional: sem chave, nunca há conflito.
func TestStart_SemChaveNaoConflita(t *testing.T) {
	svc := services.NewWorkflowService(testDB)
	ctx := context.Background()
	in := services.StartWorkflowInput{WorkflowType: "PedidoWorkflow"}

	a, err := svc.Start(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Start(ctx, in)
	if err != nil {
		t.Fatal(err)
	}

	if a.ID == b.ID {
		t.Fatal("deveriam ser workflows diferentes")
	}
	if a.Key != nil || b.Key != nil {
		t.Fatalf("sem chave, o campo deveria ser nulo: %v %v", a.Key, b.Key)
	}
}

// Critério: validação com mensagens claras, e nada é gravado quando falha.
func TestStart_DadosInvalidosNaoGravamNada(t *testing.T) {
	svc := services.NewWorkflowService(testDB)

	var antes int64
	if err := testDB.Model(&domain.Workflow{}).Count(&antes).Error; err != nil {
		t.Fatal(err)
	}

	_, err := svc.Start(context.Background(), services.StartWorkflowInput{WorkflowType: ""})

	var verr *services.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("esperava *ValidationError, got %v", err)
	}

	var depois int64
	if err := testDB.Model(&domain.Workflow{}).Count(&depois).Error; err != nil {
		t.Fatal(err)
	}
	if antes != depois {
		t.Fatalf("nenhum workflow deveria ter sido criado: antes=%d depois=%d", antes, depois)
	}
}
