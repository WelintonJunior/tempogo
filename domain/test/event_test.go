package test

import (
	"encoding/json"
	"testing"

	"github.com/WelintonJunior/tempogo/domain"
)

func TestRoundTrip_WorkflowStarted(t *testing.T) {
	in := domain.WorkflowStartedPayload{
		WorkflowType: "PedidoWorkflow",
		Input:        json.RawMessage(`{"pedido_id":"123","valor":100}`),
	}

	ev, err := domain.NewEvent(1, 1, domain.WorkflowStarted, in)
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}

	var lido domain.Event
	if err := json.Unmarshal(data, &lido); err != nil {
		t.Fatal(err)
	}

	if lido.ID != 1 || lido.WorkflowID != 1 || lido.Type != domain.WorkflowStarted {
		t.Fatalf("cabeçalho mudou: %+v", lido)
	}

	var out domain.WorkflowStartedPayload
	if err := lido.Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.WorkflowType != in.WorkflowType {
		t.Fatalf("workflow_type mudou: got %q, want %q", out.WorkflowType, in.WorkflowType)
	}
	if string(out.Input) != string(in.Input) {
		t.Fatalf("input mudou: got %s, want %s", out.Input, in.Input)
	}
}

// TODO - testes dos outros eventos

func TestRoundTrip_ActivityCompleted(t *testing.T) {
	in := domain.ActivityCompletedPayload{
		ActivityID: "cobrar-cartao",
		Result:     json.RawMessage(`{"valor":100}`),
	}

	ev, err := domain.NewEvent(3, 1, domain.ActivityCompleted, in)
	if err != nil {
		t.Fatal(err)
	}

	bytes, _ := json.Marshal(ev)
	var lido domain.Event
	if err := json.Unmarshal(bytes, &lido); err != nil {
		t.Fatal(err)
	}

	var out domain.ActivityCompletedPayload
	if err := lido.Decode(&out); err != nil {
		t.Fatal(err)
	}
	if lido.ID != 3 || lido.Type != domain.ActivityCompleted || out.ActivityID != "cobrar-cartao" {
		t.Fatalf("evento mudou na ida e volta: %+v", lido)
	}
}

func TestRoundTrip_ActivityFailed(t *testing.T) {
	in := domain.ActivityFailedPayload{
		ActivityID: "cobrar-cartao",
		Error:      "cartão recusado",
		Attempt:    1,
	}

	ev, err := domain.NewEvent(3, 1, domain.ActivityFailed, in)
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}

	var lido domain.Event
	if err := json.Unmarshal(data, &lido); err != nil {
		t.Fatal(err)
	}

	if lido.ID != ev.ID || lido.WorkflowID != ev.WorkflowID || lido.Type != ev.Type {
		t.Fatalf("cabeçalho mudou: got %+v, want %+v", lido, ev)
	}

	if !lido.Timestamp.Equal(ev.Timestamp) {
		t.Fatalf("timestamp mudou: got %v, want %v", lido.Timestamp, ev.Timestamp)
	}

	var out domain.ActivityFailedPayload
	if err := lido.Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("payload mudou: got %+v, want %+v", out, in)
	}
}
