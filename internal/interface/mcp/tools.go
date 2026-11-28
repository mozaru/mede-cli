package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mozaru/mede-cli/internal/interface/cli"
)

func strArg(args map[string]any, key string) string {
	if v, ok := args[key].(string); ok {
		return v
	}
	return ""
}

func boolArg(args map[string]any, key string) bool {
	if v, ok := args[key].(bool); ok {
		return v
	}
	return false
}

func strSliceArg(args map[string]any, key string) []string {
	raw, ok := args[key].([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, item := range raw {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

func okText(text string) ToolCallResult {
	return ToolCallResult{Content: []ContentBlock{{Type: "text", Text: text}}}
}

func okJSON(v any) ToolCallResult {
	b, _ := json.MarshalIndent(v, "", "  ")
	return ToolCallResult{Content: []ContentBlock{{Type: "text", Text: string(b)}}}
}

func errResult(err error) ToolCallResult {
	return ToolCallResult{
		Content: []ContentBlock{{Type: "text", Text: err.Error()}},
		IsError: true,
	}
}

func listTools() []ToolDefinition {
	emptyObj := map[string]any{"type": "object", "properties": map[string]any{}}
	return []ToolDefinition{
		{Name: "mede_status", Description: "Mostra o estado operacional atual do projeto, ciclo, fase e ações disponíveis.", InputSchema: emptyObj},
		{Name: "mede_config_init", Description: "Cria mede.config.json padrão caso ainda não exista.", InputSchema: emptyObj},
		{Name: "mede_config_get", Description: "Retorna o conteúdo atual validado de mede.config.json.", InputSchema: emptyObj},
		{
			Name:        "mede_init",
			Description: "Inicializa a baseline documental ou reconstrói o banco SQLite local a partir de docs/.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"prompt": map[string]any{"type": "string", "description": "Contexto inicial opcional"},
					"files":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
			},
		},
		{
			Name:        "mede_cycle_start",
			Description: "Inicia um novo ciclo metodológico MEDE (12 fases sequenciais), cria snapshot dos documentos vivos e retorna o prompt e instruções da Fase 1 para a LLM executar sem precisar de API Key.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"prompt":      map[string]any{"type": "string", "description": "Prompt causal descrevendo o evento/entrega"},
					"files":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Arquivos ou diretórios de contexto (ex: memory-stage-001.md)"},
					"autoApprove": map[string]any{"type": "boolean", "description": "Se true, ativa loop automático: cada submissão válida aprova a fase e retorna imediatamente o prompt da próxima fase"},
				},
			},
		},
		{Name: "mede_get_phase_prompt", Description: "Retorna o prompt estruturado e documentos de entrada da fase atual.", InputSchema: emptyObj},
		{
			Name:        "mede_submit_proposal",
			Description: "Submete a proposta gerada pela LLM (JSON em EXTRACT_BACKLOG ou diff unificado @@ -a,b +c,d @@ nas demais fases). O mede-cli valida, calcula diffs, reconstrói blocos BEGIN-END e, se autoApprove estiver ativo, aprova e retorna o prompt da próxima fase.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"content"},
				"properties": map[string]any{
					"content":     map[string]any{"type": "string", "description": "Resposta gerada pela LLM (JSON ou unified diff)"},
					"autoApprove": map[string]any{"type": "boolean", "description": "Se true, aprova automaticamente após validar e retorna a próxima fase"},
				},
			},
		},
		{
			Name:        "mede_pending",
			Description: "Lista os trecho-diffs pendentes do change-set atual.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"all": map[string]any{"type": "boolean"}}},
		},
		{
			Name:        "mede_apply",
			Description: "Aplica o trecho-diff atual ou todos (-a).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"all": map[string]any{"type": "boolean"}}},
		},
		{
			Name:        "mede_discard",
			Description: "Descarta o trecho-diff atual ou todos (-a).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"all": map[string]any{"type": "boolean"}}},
		},
		{
			Name:        "mede_approve",
			Description: "Aprova a fase atual e retorna o prompt da próxima fase. Com all=true ativa o loop automático.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"all": map[string]any{"type": "boolean"}}},
		},
		{
			Name:        "mede_reject",
			Description: "Rejeita a fase atual (rejeitar ATA encerra o ciclo e restaura snapshot; demais fases pulam para a próxima).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"all": map[string]any{"type": "boolean"}}},
		},
		{
			Name:        "mede_refine",
			Description: "Envia instrução de refinamento para a fase atual e retorna novo prompt.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"prompt": map[string]any{"type": "string"},
					"files":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
			},
		},
		{Name: "mede_reset", Description: "Reseta a fase atual descartando a proposta corrente.", InputSchema: emptyObj},
		{
			Name:        "mede_files",
			Description: "Lista arquivos alterados/criados no ciclo atual (ou no snapshot com backup=true).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"backup": map[string]any{"type": "boolean"}}},
		},
		{
			Name:        "mede_cat",
			Description: "Lê o conteúdo de um arquivo do ciclo atual.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"file"},
				"properties": map[string]any{
					"file":   map[string]any{"type": "string"},
					"backup": map[string]any{"type": "boolean"},
				},
			},
		},
		{
			Name:        "mede_diff",
			Description: "Mostra o diff de um arquivo no ciclo atual.",
			InputSchema: map[string]any{
				"type":       "object",
				"required":   []string{"file"},
				"properties": map[string]any{"file": map[string]any{"type": "string"}},
			},
		},
		{
			Name:        "mede_validate",
			Description: "Verifica consistência causal do backlog (replay de entendimento-inicial + ESM + LEG vs situacao-atual.md).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"strict": map[string]any{"type": "boolean"}}},
		},
		{Name: "mede_commit", Description: "Finaliza o ciclo mantendo todas as alterações aprovadas.", InputSchema: emptyObj},
		{Name: "mede_rollback", Description: "Cancela o ciclo e restaura integralmente o snapshot inicial.", InputSchema: emptyObj},
	}
}

func (s *Server) callTool(ctx context.Context, p ToolCallParams) ToolCallResult {
	c, err := cli.NewContainer(s.projectRoot)
	if err != nil {
		return errResult(err)
	}
	defer c.Close()

	switch p.Name {
	case "mede_status":
		out, err := c.StatusService.ShowStatus()
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_config_init":
		out, err := c.ConfigService.Init()
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_config_get":
		out, err := c.ConfigService.Show()
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_init":
		res, err := c.CycleService.StartInit(ctx, strArg(p.Arguments, "prompt"), strSliceArg(p.Arguments, "files"), true, false)
		if err != nil {
			return errResult(err)
		}
		return okJSON(res)
	case "mede_cycle_start":
		res, err := c.CycleService.StartCycle(ctx, strArg(p.Arguments, "prompt"), strSliceArg(p.Arguments, "files"), true, boolArg(p.Arguments, "autoApprove"))
		if err != nil {
			return errResult(err)
		}
		return okJSON(res)
	case "mede_get_phase_prompt":
		gp, err := c.CycleService.GetCurrentGuidedPrompt()
		if err != nil {
			return errResult(err)
		}
		return okJSON(gp)
	case "mede_submit_proposal":
		res, err := c.CycleService.SubmitProposal(ctx, strArg(p.Arguments, "content"), boolArg(p.Arguments, "autoApprove"))
		if err != nil {
			return errResult(err)
		}
		return okJSON(res)
	case "mede_pending":
		out, err := c.ChangesService.Pending(boolArg(p.Arguments, "all"))
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_apply":
		out, err := c.ChangesService.Apply(boolArg(p.Arguments, "all"))
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_discard":
		out, err := c.ChangesService.Discard(boolArg(p.Arguments, "all"))
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_approve":
		res, err := c.CycleService.Approve(ctx, boolArg(p.Arguments, "all"), true)
		if err != nil {
			return errResult(err)
		}
		return okJSON(res)
	case "mede_reject":
		res, err := c.CycleService.Reject(ctx, boolArg(p.Arguments, "all"), true)
		if err != nil {
			return errResult(err)
		}
		return okJSON(res)
	case "mede_refine":
		res, err := c.CycleService.Refine(ctx, strArg(p.Arguments, "prompt"), strSliceArg(p.Arguments, "files"), true)
		if err != nil {
			return errResult(err)
		}
		return okJSON(res)
	case "mede_reset":
		out, err := c.CycleService.Reset(ctx)
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_files":
		out, err := c.FilesService.List(boolArg(p.Arguments, "backup"))
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_cat":
		out, err := c.FilesService.Cat(strArg(p.Arguments, "file"), boolArg(p.Arguments, "backup"))
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_diff":
		out, err := c.FilesService.Diff(strArg(p.Arguments, "file"))
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_validate":
		res, _, err := c.ValidateService.Validate(boolArg(p.Arguments, "strict"))
		if err != nil {
			return errResult(err)
		}
		return okJSON(res)
	case "mede_commit":
		out, err := c.CycleService.Commit()
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	case "mede_rollback":
		out, err := c.CycleService.Rollback()
		if err != nil {
			return errResult(err)
		}
		return okText(out)
	default:
		return errResult(fmt.Errorf("unknown tool: %s", p.Name))
	}
}

func listResources() []ResourceDefinition {
	return []ResourceDefinition{
		{URI: "mede://status", Name: "MEDE Status", Description: "Estado operacional do projeto MEDE", MimeType: "text/plain"},
		{URI: "mede://config", Name: "MEDE Config", Description: "Configuração mede.config.json", MimeType: "application/json"},
		{URI: "mede://phase/current-prompt", Name: "Current Phase Prompt", Description: "Prompt estruturado da fase atual", MimeType: "application/json"},
	}
}

func (s *Server) readResource(uri string) (map[string]any, error) {
	c, err := cli.NewContainer(s.projectRoot)
	if err != nil {
		return nil, err
	}
	defer c.Close()

	switch uri {
	case "mede://status":
		txt, err := c.StatusService.ShowStatus()
		if err != nil {
			return nil, err
		}
		return map[string]any{"contents": []map[string]any{{"uri": uri, "mimeType": "text/plain", "text": txt}}}, nil
	case "mede://config":
		txt, err := c.ConfigService.Show()
		if err != nil {
			return nil, err
		}
		return map[string]any{"contents": []map[string]any{{"uri": uri, "mimeType": "application/json", "text": txt}}}, nil
	case "mede://phase/current-prompt":
		gp, err := c.CycleService.GetCurrentGuidedPrompt()
		if err != nil {
			return nil, err
		}
		b, _ := json.MarshalIndent(gp, "", "  ")
		return map[string]any{"contents": []map[string]any{{"uri": uri, "mimeType": "application/json", "text": string(b)}}}, nil
	default:
		return nil, fmt.Errorf("resource not found: %s", uri)
	}
}

func listPrompts() []PromptDefinition {
	return []PromptDefinition{
		{
			Name:        "mede-run-cycle",
			Description: "Orquestra um ciclo MEDE completo sem API Key executando fase por fase com isolamento de contexto",
			Arguments:   []PromptArgument{{Name: "prompt", Description: "Descrição causal da entrega", Required: true}},
		},
		{
			Name:        "mede-execute-current-phase",
			Description: "Executa apenas a fase atual do ciclo MEDE ativo",
		},
	}
}

func (s *Server) getPrompt(name string, args map[string]string) (map[string]any, error) {
	switch name {
	case "mede-run-cycle":
		p := args["prompt"]
		return map[string]any{
			"description": "Orquestração guiada de ciclo MEDE",
			"messages": []map[string]any{
				{
					"role": "user",
					"content": map[string]any{
						"type": "text",
						"text": fmt.Sprintf("Inicie um ciclo MEDE chamando `mede_cycle_start` com prompt %q e autoApprove=true. Para cada fase retornada, execute apenas o prompt da fase com contexto isolado e envie a resposta via `mede_submit_proposal` até que cycleStatus seja AWAITING_COMMIT. Ao final, execute `mede_validate` e `mede_commit`.", p),
					},
				},
			},
		}, nil
	case "mede-execute-current-phase":
		return map[string]any{
			"description": "Execução da fase atual",
			"messages": []map[string]any{
				{
					"role": "user",
					"content": map[string]any{
						"type": "text",
						"text": "Chame `mede_get_phase_prompt`, gere a proposta no formato exigido e envie via `mede_submit_proposal`.",
					},
				},
			},
		}, nil
	default:
		return nil, fmt.Errorf("prompt not found: %s", name)
	}
}
