package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxWorkflowTypeLen = 100
	maxWorkflowKeyLen  = 200
	maxInputBytes      = 1 << 20 // 1 MB
)

var workflowTypePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// FieldError aponta UM campo errado e diz o que corrigir.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError reúne todos os campos errados de uma vez,
// para o cliente corrigir tudo em uma tentativa só.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	msgs := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		msgs[i] = f.Field + ": " + f.Message
	}
	return "dados inválidos: " + strings.Join(msgs, "; ")
}

type StartWorkflowInput struct {
	WorkflowType string
	WorkflowKey  string
	Input        json.RawMessage
}

// ValidateStart confere os dados e devolve uma cópia já normalizada:
// espaços das pontas removidos e input vazio/null virando {}.
// Quando há erro, devolve *ValidationError com todos os campos problemáticos.
func ValidateStart(in StartWorkflowInput) (StartWorkflowInput, error) {
	var fields []FieldError
	add := func(field, msg string) { fields = append(fields, FieldError{Field: field, Message: msg}) }

	in.WorkflowType = strings.TrimSpace(in.WorkflowType)
	in.WorkflowKey = strings.TrimSpace(in.WorkflowKey)

	switch {
	case in.WorkflowType == "":
		add("workflow_type", "é obrigatório")
	case len(in.WorkflowType) > maxWorkflowTypeLen:
		add("workflow_type", fmt.Sprintf("deve ter no máximo %d caracteres", maxWorkflowTypeLen))
	case !workflowTypePattern.MatchString(in.WorkflowType):
		add("workflow_type", "deve conter apenas letras, números, '_', '-' e '.'")
	}

	if utf8.RuneCountInString(in.WorkflowKey) > maxWorkflowKeyLen {
		add("workflow_key", fmt.Sprintf("deve ter no máximo %d caracteres", maxWorkflowKeyLen))
	}

	input := bytes.TrimSpace(in.Input)
	switch {
	case len(input) == 0 || string(input) == "null":
		in.Input = json.RawMessage(`{}`)
	case len(input) > maxInputBytes:
		add("input", fmt.Sprintf("deve ter no máximo %d bytes", maxInputBytes))
	case !json.Valid(input):
		add("input", "deve ser um JSON válido")
	default:
		in.Input = input
	}

	if len(fields) > 0 {
		return in, &ValidationError{Fields: fields}
	}
	return in, nil
}
