package repositories_test

// Testes de integração do EventRepository com um Postgres real (testcontainers-go).
//
// Pré-requisito: Docker rodando.
// Rodar: go test ./... -run TestAppend -v

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/WelintonJunior/tempogo/domain"
	repositories "github.com/WelintonJunior/tempogo/repositories"
	"github.com/WelintonJunior/tempogo/testutil"
	"gorm.io/gorm"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run sobe UM container Postgres para todos os testes do pacote.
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

// Cada teste cria o SEU workflow, então um não interfere no outro.
// (events.workflow_id tem chave estrangeira para workflows, então o workflow precisa existir.)
func newWorkflowID(t *testing.T) int64 {
	t.Helper()
	wf := domain.Workflow{Type: "TesteWorkflow", Status: domain.WorkflowStatusRunning}
	if err := testDB.Create(&wf).Error; err != nil {
		t.Fatal(err)
	}
	return wf.ID
}

// makeEvents cria n eventos com IDs sequenciais a partir de firstID.
func makeEvents(t *testing.T, workflowID int64, firstID int64, n int) []domain.Event {
	t.Helper()
	events := make([]domain.Event, n)
	for i := range events {
		id := firstID + int64(i)
		ev, err := domain.NewEvent(id, workflowID, domain.TimerFired,
			domain.TimerFiredPayload{TimerID: fmt.Sprintf("timer-%d", id)})
		if err != nil {
			t.Fatal(err)
		}
		events[i] = ev
	}
	return events
}

func storedIDs(t *testing.T, workflowID int64) []int64 {
	t.Helper()
	var ids []int64
	err := testDB.Table("events").
		Where("workflow_id = ?", workflowID).
		Order("id").
		Pluck("id", &ids).Error
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// ---------- testes ----------

// Critério: gravação de múltiplos eventos em uma única operação.
func TestAppend_GravaVariosEventos(t *testing.T) {
	repo := repositories.NewEventRepository(testDB)
	wf := newWorkflowID(t)

	if err := repo.Append(context.Background(), wf, 0, makeEvents(t, wf, 1, 3)); err != nil {
		t.Fatalf("Append: %v", err)
	}

	ids := storedIDs(t, wf)
	if len(ids) != 3 || ids[0] != 1 || ids[1] != 2 || ids[2] != 3 {
		t.Fatalf("esperava IDs [1 2 3], got %v", ids)
	}
}

// Critério: tudo ou nada. Se um evento do lote falha, nenhum é gravado.
func TestAppend_TudoOuNada(t *testing.T) {
	repo := repositories.NewEventRepository(testDB)
	wf := newWorkflowID(t)

	events := makeEvents(t, wf, 1, 3)
	events[2].Payload = json.RawMessage("isto não é json") // o Postgres recusa no jsonb

	err := repo.Append(context.Background(), wf, 0, events)
	if err == nil {
		t.Fatal("esperava erro por payload inválido, got nil")
	}

	if ids := storedIDs(t, wf); len(ids) != 0 {
		t.Fatalf("nenhum evento deveria ter sido gravado, got IDs %v", ids)
	}
}

// Critério: controle de concorrência otimista.
// N escritores tentam gravar o MESMO evento (ID 2) ao mesmo tempo: só um pode ganhar.
func TestAppend_ConcorrenciaOtimista(t *testing.T) {
	repo := repositories.NewEventRepository(testDB)
	ctx := context.Background()
	wf := newWorkflowID(t)

	// estado inicial: o evento 1 já existe
	if err := repo.Append(ctx, wf, 0, makeEvents(t, wf, 1, 1)); err != nil {
		t.Fatal(err)
	}

	const writers = 10

	// monta os eventos aqui, na goroutine do teste (t.Fatal não pode ser chamado nas outras)
	batches := make([][]domain.Event, writers)
	for i := range batches {
		batches[i] = makeEvents(t, wf, 2, 1)
	}

	start := make(chan struct{})
	results := make(chan error, writers)
	var wg sync.WaitGroup

	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(events []domain.Event) {
			defer wg.Done()
			<-start // todos largam juntos
			results <- repo.Append(ctx, wf, 1, events)
		}(batches[i])
	}

	close(start)
	wg.Wait()
	close(results)

	var ok, conflicts int
	for err := range results {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, repositories.ErrConcurrentWrite):
			conflicts++
		default:
			t.Fatalf("erro inesperado: %v", err)
		}
	}

	if ok != 1 || conflicts != writers-1 {
		t.Fatalf("esperava 1 sucesso e %d conflitos, got %d sucessos e %d conflitos", writers-1, ok, conflicts)
	}
	if ids := storedIDs(t, wf); len(ids) != 2 {
		t.Fatalf("esperava 2 eventos no banco, got IDs %v", ids)
	}
}

// Quem leu um estado antigo não consegue gravar por cima.
func TestAppend_EstadoDesatualizado(t *testing.T) {
	repo := repositories.NewEventRepository(testDB)
	ctx := context.Background()
	wf := newWorkflowID(t)

	if err := repo.Append(ctx, wf, 0, makeEvents(t, wf, 1, 1)); err != nil {
		t.Fatal(err)
	}

	// este escritor "acha" que o workflow ainda está vazio (expectedLastID = 0)
	err := repo.Append(ctx, wf, 0, makeEvents(t, wf, 1, 1))
	if !errors.Is(err, repositories.ErrConcurrentWrite) {
		t.Fatalf("esperava ErrConcurrentWrite, got %v", err)
	}
}

// IDs precisam ser consecutivos a partir do último conhecido.
func TestAppend_SequenciaInvalida(t *testing.T) {
	repo := repositories.NewEventRepository(testDB)
	wf := newWorkflowID(t)

	events := makeEvents(t, wf, 1, 2)
	events[1].ID = 3 // pulou o 2

	err := repo.Append(context.Background(), wf, 0, events)
	if !errors.Is(err, repositories.ErrInvalidSequence) {
		t.Fatalf("esperava ErrInvalidSequence, got %v", err)
	}
	if ids := storedIDs(t, wf); len(ids) != 0 {
		t.Fatalf("nada deveria ter sido gravado, got IDs %v", ids)
	}
}

// Critério: eventos são imutáveis (sem UPDATE/DELETE), garantido pelo banco.
func TestBanco_BloqueiaUpdateEDelete(t *testing.T) {
	var triggers int64
	if err := testDB.Raw(
		"SELECT count(*) FROM pg_trigger WHERE tgname = 'events_immutable' AND NOT tgisinternal",
	).Scan(&triggers).Error; err != nil {
		t.Fatal(err)
	}
	if triggers == 0 {
		t.Fatal("o trigger events_immutable não existe: o MigrateApply não o criou")
	}

	repo := repositories.NewEventRepository(testDB)
	wf := newWorkflowID(t)

	if err := repo.Append(context.Background(), wf, 0, makeEvents(t, wf, 1, 1)); err != nil {
		t.Fatal(err)
	}

	err := testDB.Exec("UPDATE events SET type = 'Adulterado' WHERE workflow_id = ?", wf).Error
	if err == nil || !strings.Contains(err.Error(), "imutáveis") {
		t.Fatalf("UPDATE deveria ser bloqueado pelo trigger, got %v", err)
	}

	err = testDB.Exec("DELETE FROM events WHERE workflow_id = ?", wf).Error
	if err == nil || !strings.Contains(err.Error(), "imutáveis") {
		t.Fatalf("DELETE deveria ser bloqueado pelo trigger, got %v", err)
	}

	if ids := storedIDs(t, wf); len(ids) != 1 {
		t.Fatalf("o evento deveria continuar no banco, got IDs %v", ids)
	}
}
