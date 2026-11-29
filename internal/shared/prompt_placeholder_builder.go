package shared

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/enums"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
)

type PlaceholderContext struct {
	Config        *entities.MedeConfigModel
	CycleNumber   int
	ReferenceDate string
}

type itemComparison struct {
	Current              entities.BacklogItem
	Previous             *entities.BacklogItem
	IsNewInPeriod        bool
	WasDeliveredInPeriod bool
	ChangedInPeriod      bool
}

type PromptPlaceholderBuilder struct {
	backlogRepo interfaces.IBacklogRepository
	parser      *CurrentStateParser
}

func NewPromptPlaceholderBuilder(backlogRepo interfaces.IBacklogRepository, parser *CurrentStateParser) *PromptPlaceholderBuilder {
	return &PromptPlaceholderBuilder{
		backlogRepo: backlogRepo,
		parser:      parser,
	}
}

var allPlaceholderKeys = []string{
	"##TABELA_INTERVENCAO##",
	"##TABELA_BACKLOG_RECENTE##",
	"##TABELA_ESTATISTICA_ENTREGA##",
	"##TABELA_BACKLOG_INICIAL##",
	"##TABELA_SITUACAO_ATUAL##",
	"##NOME_PROJETO##",
	"##CLIENTE##",
	"##FORNECEDOR##",
	"##CICLO_CORRENTE##",
	"##DATA_REFERENCIA##",
	"##TOTAL_ENTREGUES##",
	"##TOTAL_EM_ANDAMENTO##",
	"##TOTAL_PENDENTES##",
	"##TOTAL_CANCELADOS##",
	"##TOTAL_ENTREGUES_CICLO##",
	"##NOVOS_CICLO##",
	"##PERCENTUAL_ENTREGA##",
	"##TABELA_ENTREGUES##",
	"##TABELA_EM_ANDAMENTO##",
	"##TABELA_CANCELADOS##",
	"##TABELA_PENDENTES##",
	"##TABELA_NOVOS_CICLO##",
}

func (b *PromptPlaceholderBuilder) BuildAll(projectID int64, previousCurrentStatePath string, ctx *PlaceholderContext) map[string]string {
	items, _ := b.backlogRepo.List(projectID)
	var prevState CurrentStateParserResult
	if b.parser != nil && previousCurrentStatePath != "" {
		prevState = b.parser.Parse(previousCurrentStatePath)
	}
	comps := compareWithPrevious(items, prevState)

	totalDelivered := countDelivered(items)
	totalNonCancelled := 0
	for _, it := range items {
		if enums.NormalizeStatus(it.Status) != enums.NormalizeStatus(string(enums.BacklogStatusCancelado)) {
			totalNonCancelled++
		}
	}
	pct := 0.0
	if totalNonCancelled > 0 {
		pct = float64(totalDelivered) / float64(totalNonCancelled) * 100.0
	}

	projName, clientName, supplierName := "—", "—", "—"
	cycleStr, refDate := "—", "—"
	if ctx != nil {
		if ctx.Config != nil {
			if strings.TrimSpace(ctx.Config.ProjectName) != "" {
				projName = ctx.Config.ProjectName
			}
			if strings.TrimSpace(ctx.Config.ClientName) != "" {
				clientName = ctx.Config.ClientName
			}
			if strings.TrimSpace(ctx.Config.SupplierName) != "" {
				supplierName = ctx.Config.SupplierName
			}
		}
		if ctx.CycleNumber > 0 {
			cycleStr = fmt.Sprintf("%03d", ctx.CycleNumber)
		}
		if strings.TrimSpace(ctx.ReferenceDate) != "" {
			refDate = ctx.ReferenceDate
		}
	}

	deliveredCycle := 0
	newCycle := 0
	for _, c := range comps {
		if c.WasDeliveredInPeriod {
			deliveredCycle++
		}
		if c.IsNewInPeriod {
			newCycle++
		}
	}

	return map[string]string{
		"##TABELA_INTERVENCAO##":         buildInterventionTable(items),
		"##TABELA_BACKLOG_RECENTE##":     buildRecentBacklogTable(comps),
		"##TABELA_ESTATISTICA_ENTREGA##": buildDeliveryStatistics(items),
		"##TABELA_BACKLOG_INICIAL##":     buildInitialBacklogTable(items),
		"##TABELA_SITUACAO_ATUAL##":      buildCurrentStateTable(items),
		"##NOME_PROJETO##":               projName,
		"##CLIENTE##":                    clientName,
		"##FORNECEDOR##":                 supplierName,
		"##CICLO_CORRENTE##":             cycleStr,
		"##DATA_REFERENCIA##":            refDate,
		"##TOTAL_ENTREGUES##":            fmt.Sprintf("%d", totalDelivered),
		"##TOTAL_EM_ANDAMENTO##":         fmt.Sprintf("%d", countInProgress(items)),
		"##TOTAL_PENDENTES##":            fmt.Sprintf("%d", countPending(items)),
		"##TOTAL_CANCELADOS##":           fmt.Sprintf("%d", countCancelled(items)),
		"##TOTAL_ENTREGUES_CICLO##":      fmt.Sprintf("%d", deliveredCycle),
		"##NOVOS_CICLO##":                fmt.Sprintf("%d", newCycle),
		"##PERCENTUAL_ENTREGA##":         formatPercent(pct) + "%",
		"##TABELA_ENTREGUES##":           buildEntreguesTable(comps),
		"##TABELA_EM_ANDAMENTO##":        buildEmAndamentoTable(comps),
		"##TABELA_CANCELADOS##":          buildCanceladosTable(comps),
		"##TABELA_PENDENTES##":           buildPendentesTable(items),
		"##TABELA_NOVOS_CICLO##":         buildNovosCicloTable(comps),
	}
}

func (b *PromptPlaceholderBuilder) ReplacePlaceholders(text string, placeholders map[string]string) string {
	res := text
	for _, key := range allPlaceholderKeys {
		res = strings.ReplaceAll(res, key, placeholders[key])
	}
	return res
}

func (b *PromptPlaceholderBuilder) BuildCurrentStateIndicators(projectID int64, previousCurrentStatePath string) string {
	items, _ := b.backlogRepo.List(projectID)
	var prevState CurrentStateParserResult
	if b.parser != nil && previousCurrentStatePath != "" {
		prevState = b.parser.Parse(previousCurrentStatePath)
	}
	comps := compareWithPrevious(items, prevState)

	newCycle := 0
	for _, c := range comps {
		if c.IsNewInPeriod {
			newCycle++
		}
	}

	cor, aju, evo, bli, rnOp := 0, 0, 0, 0, 0
	for _, it := range items {
		ns := enums.NormalizeStatus(it.Status)
		if ns != "pendente" && ns != "aguardando" && ns != "aguardando formalizacao" {
			continue
		}
		switch strings.ToUpper(strings.TrimSpace(it.InterventionType)) {
		case "COR":
			cor++
		case "AJU":
			aju++
		case "EVO":
			evo++
		case "BLI":
			bli++
		}
		nat := strings.ToUpper(strings.TrimSpace(it.Nature))
		if nat == "RN" || nat == "OP" {
			rnOp++
		}
	}

	return strings.Join([]string{
		"## 2. Indicadores Consolidados",
		"",
		fmt.Sprintf("**Itens concluídos:** %d", countDelivered(items)),
		fmt.Sprintf("**Itens em andamento:** %d", countInProgress(items)),
		fmt.Sprintf("**Itens pendentes:** %d", countPending(items)),
		fmt.Sprintf("**Itens cancelados:** %d", countCancelled(items)),
		fmt.Sprintf("**Novos itens no ciclo:** %d", newCycle),
		"",
		"### Distribuição do backlog pendente",
		"",
		fmt.Sprintf("- Correções: %d", cor),
		fmt.Sprintf("- Ajustes: %d", aju),
		fmt.Sprintf("- Evoluções: %d", evo),
		fmt.Sprintf("- Backlog inicial: %d", bli),
		fmt.Sprintf("- Regras / Operação: %d", rnOp),
	}, "\n")
}

func compareWithPrevious(current []entities.BacklogItem, prev CurrentStateParserResult) []itemComparison {
	prevMap := make(map[string]entities.BacklogItem)
	for _, it := range prev.BacklogItems {
		k := strings.TrimSpace(it.ImmutableID)
		if k != "" {
			prevMap[k] = it
		}
	}

	var out []itemComparison
	for _, cur := range current {
		p, ok := prevMap[strings.TrimSpace(cur.ImmutableID)]
		var prevPtr *entities.BacklogItem
		if ok {
			prevCopy := p
			prevPtr = &prevCopy
		}
		isNew := !ok
		wasDelivered := enums.NormalizeStatus(cur.Status) == "concluido" && (!ok || enums.NormalizeStatus(p.Status) != "concluido")
		changed := !ok || strings.TrimSpace(cur.Description) != strings.TrimSpace(p.Description) ||
			enums.NormalizeStatus(cur.Status) != enums.NormalizeStatus(p.Status) ||
			strings.TrimSpace(cur.Deliver) != strings.TrimSpace(p.Deliver)
		out = append(out, itemComparison{
			Current:              cur,
			Previous:             prevPtr,
			IsNewInPeriod:        isNew,
			WasDeliveredInPeriod: wasDelivered,
			ChangedInPeriod:      changed,
		})
	}
	return out
}

func sortBacklogItems(items []entities.BacklogItem) []entities.BacklogItem {
	cp := append([]entities.BacklogItem{}, items...)
	sort.Slice(cp, func(i, j int) bool {
		a, b := cp[i], cp[j]
		if a.ReferenceDate != b.ReferenceDate {
			return a.ReferenceDate < b.ReferenceDate
		}
		if a.DocumentType != b.DocumentType {
			return a.DocumentType < b.DocumentType
		}
		if a.Nature != b.Nature {
			return a.Nature < b.Nature
		}
		if a.InterventionType != b.InterventionType {
			return a.InterventionType < b.InterventionType
		}
		if a.Sequence != b.Sequence {
			return a.Sequence < b.Sequence
		}
		return a.ImmutableID < b.ImmutableID
	})
	return cp
}

func toMarkdownTable(headers []string, rows [][]string) string {
	if len(rows) == 0 {
		empty := make([]string, len(headers))
		for i := range empty {
			empty[i] = "—"
		}
		rows = [][]string{empty}
	}
	seps := make([]string, len(headers))
	for i := range seps {
		seps[i] = "---"
	}
	var lines []string
	lines = append(lines, "| "+strings.Join(headers, " | ")+" |")
	lines = append(lines, "| "+strings.Join(seps, " | ")+" |")
	for _, r := range rows {
		escaped := make([]string, len(r))
		for i, c := range r {
			c = strings.ReplaceAll(c, "\r\n", "<br>")
			c = strings.ReplaceAll(c, "\n", "<br>")
			c = strings.ReplaceAll(c, "|", `\|`)
			escaped[i] = strings.TrimSpace(c)
		}
		lines = append(lines, "| "+strings.Join(escaped, " | ")+" |")
	}
	return strings.Join(lines, "\n")
}

func buildInterventionTable(items []entities.BacklogItem) string {
	var esm []entities.BacklogItem
	for _, it := range items {
		if strings.EqualFold(strings.TrimSpace(it.DocumentType), "ESM") {
			esm = append(esm, it)
		}
	}
	esm = sortBacklogItems(esm)
	var rows [][]string
	for _, it := range esm {
		rows = append(rows, []string{it.ImmutableID, it.Nature, it.InterventionType, it.Description, it.Source, it.Deliver, it.Status})
	}
	return toMarkdownTable([]string{"ID", "Natureza", "Tipo", "Nome", "Origem", "Entrega", "Status"}, rows)
}

func buildRecentBacklogTable(comps []itemComparison) string {
	var rows [][]string
	for _, c := range comps {
		if c.IsNewInPeriod || c.WasDeliveredInPeriod || c.ChangedInPeriod || enums.NormalizeStatus(c.Current.Status) == "concluido" {
			deliv := "Não"
			if c.WasDeliveredInPeriod {
				deliv = "Sim"
			}
			isNew := "Não"
			if c.IsNewInPeriod {
				isNew = "Sim"
			}
			ts := c.Current.UpdatedAt
			if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
				ts = parsed.Format("2006-01-02 15:04")
			}
			rows = append(rows, []string{
				c.Current.ImmutableID,
				c.Current.Nature + "/" + c.Current.InterventionType,
				c.Current.Description,
				c.Current.Source,
				c.Current.Status,
				ts,
				c.Current.Deliver,
				deliv,
				isNew,
			})
		}
	}
	return toMarkdownTable([]string{"ID", "Tipo", "Nome", "Origem", "Status", "MudouEm", "ObservacaoEntrega ou Evidencia", "FoiEntregueNoPeriodo", "EhNovoNoPeriodo"}, rows)
}

func buildEntreguesTable(comps []itemComparison) string {
	var rows [][]string
	for _, c := range comps {
		if c.WasDeliveredInPeriod {
			rows = append(rows, []string{
				c.Current.ImmutableID,
				c.Current.Nature + "/" + c.Current.InterventionType,
				c.Current.Description,
				c.Current.Source,
				c.Current.Deliver,
				c.Current.Status,
				c.Current.Ata,
			})
		}
	}
	return toMarkdownTable([]string{"ID", "Tipo", "Nome", "Origem", "Ciclo de Entrega", "Status", "Observação"}, rows)
}

func buildEmAndamentoTable(comps []itemComparison) string {
	var rows [][]string
	for _, c := range comps {
		if enums.NormalizeStatus(c.Current.Status) == "em andamento" &&
			(c.Previous == nil || enums.NormalizeStatus(c.Previous.Status) != "em andamento") {
			rows = append(rows, []string{
				c.Current.ImmutableID,
				c.Current.Nature + "/" + c.Current.InterventionType,
				c.Current.Description,
				c.Current.Source,
				c.Current.Status,
			})
		}
	}
	return toMarkdownTable([]string{"ID", "Tipo", "Nome", "Origem", "Status"}, rows)
}

func buildCanceladosTable(comps []itemComparison) string {
	var rows [][]string
	for _, c := range comps {
		if enums.NormalizeStatus(c.Current.Status) == "cancelado" &&
			(c.Previous == nil || enums.NormalizeStatus(c.Previous.Status) != "cancelado") {
			rows = append(rows, []string{
				c.Current.ImmutableID,
				c.Current.Nature + "/" + c.Current.InterventionType,
				c.Current.Description,
				c.Current.Source,
				c.Current.Status,
				c.Current.Ata,
			})
		}
	}
	return toMarkdownTable([]string{"ID", "Tipo", "Nome", "Origem", "Status", "Observação"}, rows)
}

func buildPendentesTable(items []entities.BacklogItem) string {
	var pend []entities.BacklogItem
	for _, it := range items {
		ns := enums.NormalizeStatus(it.Status)
		if ns == "pendente" || ns == "aguardando" || ns == "aguardando formalizacao" || ns == "em andamento" {
			pend = append(pend, it)
		}
	}
	pend = sortBacklogItems(pend)
	var rows [][]string
	for _, it := range pend {
		rows = append(rows, []string{it.ImmutableID, it.Nature + "/" + it.InterventionType, it.Description, it.Source, it.Status, it.Tags})
	}
	return toMarkdownTable([]string{"ID", "Tipo", "Nome", "Origem", "Status", "Prioridade"}, rows)
}

func buildNovosCicloTable(comps []itemComparison) string {
	var rows [][]string
	for _, c := range comps {
		if c.IsNewInPeriod {
			rows = append(rows, []string{
				c.Current.ImmutableID,
				c.Current.Nature + "/" + c.Current.InterventionType,
				c.Current.Description,
				c.Current.Source,
				c.Current.Status,
			})
		}
	}
	return toMarkdownTable([]string{"ID", "Tipo", "Nome", "Origem", "Status"}, rows)
}

func buildInitialBacklogTable(items []entities.BacklogItem) string {
	var bli []entities.BacklogItem
	for _, it := range items {
		if strings.EqualFold(strings.TrimSpace(it.InterventionType), "BLI") {
			bli = append(bli, it)
		}
	}
	bli = sortBacklogItems(bli)
	var rows [][]string
	for _, it := range bli {
		rows = append(rows, []string{it.ImmutableID, it.Nature, it.Description, it.Source, it.Status})
	}
	return toMarkdownTable([]string{"ID", "Tipo", "Nome", "Origem", "Status"}, rows)
}

func buildCurrentStateTable(items []entities.BacklogItem) string {
	sorted := sortBacklogItems(items)
	var rows [][]string
	for _, it := range sorted {
		rows = append(rows, []string{it.ImmutableID, it.Description, it.Tags, it.Ata, it.Source, it.Deliver, it.Status})
	}
	return toMarkdownTable([]string{"ID", "Descrição", "Tags", "Ata", "Origem", "Entrega", "Status"}, rows)
}

func buildDeliveryStatistics(items []entities.BacklogItem) string {
	deliv := countDelivered(items)
	pend := countPending(items)
	rel := 0
	for _, it := range items {
		if enums.NormalizeStatus(it.Status) != "cancelado" {
			rel++
		}
	}
	pct := 0.0
	if rel > 0 {
		pct = float64(deliv) / float64(rel) * 100.0
	}
	return fmt.Sprintf("Total itens entregues: **%d**  \nTotal itens pendentes: **%d**  \nPercentual de entrega: **%s%%**", deliv, pend, formatPercent(pct))
}

func countDelivered(items []entities.BacklogItem) int {
	c := 0
	for _, it := range items {
		if enums.NormalizeStatus(it.Status) == "concluido" {
			c++
		}
	}
	return c
}

func countPending(items []entities.BacklogItem) int {
	c := 0
	for _, it := range items {
		ns := enums.NormalizeStatus(it.Status)
		if ns == "pendente" || ns == "aguardando" || ns == "aguardando formalizacao" {
			c++
		}
	}
	return c
}

func countInProgress(items []entities.BacklogItem) int {
	c := 0
	for _, it := range items {
		if enums.NormalizeStatus(it.Status) == "em andamento" {
			c++
		}
	}
	return c
}

func countCancelled(items []entities.BacklogItem) int {
	c := 0
	for _, it := range items {
		if enums.NormalizeStatus(it.Status) == "cancelado" {
			c++
		}
	}
	return c
}

func formatPercent(v float64) string {
	return strings.ReplaceAll(fmt.Sprintf("%.1f", v), ".", ",")
}
