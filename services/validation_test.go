package services_test

// Testes unitários da validação: não precisam de Docker nem de banco.
// Rodar: go test ./services/ -v

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/WelintonJunior/tempogo/services"
)

func TestValidateStart_Valido(t *testing.T) {
	in := services.StartWorkflowInput{
		WorkflowType: "  PedidoWorkflow ",
		WorkflowKey:  " pedido-123 ",
		Input:        json.RawMessage(`  {"pedido_id":"123"}  `),
	}

	out, err := services.ValidateStart(in)
	if err != nil {
		t.Fatalf("esperava válido, got %v", err)
	}
	if out.WorkflowType != "PedidoWorkflow" || out.WorkflowKey != "pedido-123" {
		t.Fatalf("esperava campos sem espaços, got %+v", out)
	}
	if string(out.Input) != `{"pedido_id":"123"}` {
		t.Fatalf("input mudou: %s", out.Input)
	}
}

func TestValidateStart_InputVazioViraObjetoVazio(t *testing.T) {
	for _, raw := range []string{"", "   ", "null"} {
		out, err := services.ValidateStart(services.StartWorkflowInput{
			WorkflowType: "PedidoWorkflow",
			Input:        json.RawMessage(raw),
		})
		if err != nil {
			t.Fatalf("input %q: esperava válido, got %v", raw, err)
		}
		if string(out.Input) != "{}" {
			t.Fatalf("input %q: esperava {}, got %s", raw, out.Input)
		}
	}
}

func TestValidateStart_ChaveOpcional(t *testing.T) {
	out, err := services.ValidateStart(services.StartWorkflowInput{WorkflowType: "PedidoWorkflow"})
	if err != nil {
		t.Fatal(err)
	}
	if out.WorkflowKey != "" {
		t.Fatalf("esperava chave vazia, got %q", out.WorkflowKey)
	}
}

func TestValidateStart_Invalidos(t *testing.T) {
	casos := []struct {
		nome        string
		in          services.StartWorkflowInput
		campo       string
		msgContains string
	}{
		{"tipo vazio", services.StartWorkflowInput{}, "workflow_type", "obrigatório"},
		{"tipo só com espaços", services.StartWorkflowInput{WorkflowType: "   "}, "workflow_type", "obrigatório"},
		{"tipo grande demais", services.StartWorkflowInput{WorkflowType: strings.Repeat("a", 101)}, "workflow_type", "no máximo 100"},
		{"tipo com caractere inválido", services.StartWorkflowInput{WorkflowType: "Pedido Workflow"}, "workflow_type", "apenas letras"},
		{"tipo com acento", services.StartWorkflowInput{WorkflowType: "Pedído"}, "workflow_type", "apenas letras"},
		{"chave grande demais", services.StartWorkflowInput{WorkflowType: "Ok", WorkflowKey: strings.Repeat("k", 201)}, "workflow_key", "no máximo 200"},
		{"input não é JSON", services.StartWorkflowInput{WorkflowType: "Ok", Input: json.RawMessage(`{quebrado`)}, "input", "JSON válido"},
		{"input grande demais", services.StartWorkflowInput{WorkflowType: "Ok", Input: json.RawMessage(`"` + strings.Repeat("x", 1<<20) + `"`)}, "input", "no máximo"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := services.ValidateStart(c.in)

			var verr *services.ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("esperava *ValidationError, got %v", err)
			}

			achou := false
			for _, f := range verr.Fields {
				if f.Field == c.campo && strings.Contains(f.Message, c.msgContains) {
					achou = true
				}
			}
			if !achou {
				t.Fatalf("esperava erro no campo %q contendo %q, got %+v", c.campo, c.msgContains, verr.Fields)
			}
		})
	}
}

// O cliente deve ver TODOS os problemas de uma vez, e não um por tentativa.
func TestValidateStart_ReuneVariosErros(t *testing.T) {
	_, err := services.ValidateStart(services.StartWorkflowInput{
		WorkflowType: "",
		Input:        json.RawMessage(`{quebrado`),
	})

	var verr *services.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("esperava *ValidationError, got %v", err)
	}
	if len(verr.Fields) != 2 {
		t.Fatalf("esperava 2 campos com erro, got %+v", verr.Fields)
	}
}
