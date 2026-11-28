package shared

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
)

type MarkdownTable struct {
	Headers []string
	Rows    [][]string
}

type ClassificationCounter struct {
	Key                string
	LastSequenceNumber int
}

type CurrentStateMetadata struct {
	SystemName              string
	ReferenceDate           string
	SourceDescription       string
	TotalParsedItems        int
	TotalFormalBacklogItems int
	ClassificationCounters  []ClassificationCounter
}

type CurrentStateParserResult struct {
	BacklogItems []entities.BacklogItem
	Metadata     CurrentStateMetadata
}

type InitialUnderstandingMetadata struct {
	SystemName       string
	Objective        string
	Summary          string
	TotalParsedItems int
}

type InitialUnderstandingParserResult struct {
	BacklogItems []entities.BacklogItem
	Metadata     InitialUnderstandingMetadata
}

var (
	formalBacklogIDRe = regexp.MustCompile(`^(DEI|ESM|LEG)-(\d{8})(?:-(\d{3}))?-(RF|NF|RN|UX|OP|AR)-(BLI|COR|AJU|EVO)-(\d{4})$`)
	separatorLineRe   = regexp.MustCompile(`^:?-{3,}:?(?:\s+:?-{3,}:?)*$`)
	trailingDigitsRe  = regexp.MustCompile(`(\d+)$`)
	h1ExtractRe       = regexp.MustCompile(`(?m)^#\s+(.+)$`)
)

func IsEmptyCell(v string) bool {
	c := strings.TrimSpace(v)
	return c == "" || c == "-" || c == "—" || c == "–"
}

func ExtractMarkdownTables(content string) []MarkdownTable {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var tables []MarkdownTable

	i := 0
	for i < len(lines)-1 {
		headerLine := strings.TrimSpace(lines[i])
		sepLine := strings.TrimSpace(lines[i+1])
		if strings.Contains(headerLine, "|") && isSeparatorLine(sepLine) {
			headers := parseTableLine(headerLine)
			var rows [][]string
			i += 2
			for i < len(lines) && strings.Contains(strings.TrimSpace(lines[i]), "|") {
				rows = append(rows, parseTableLine(strings.TrimSpace(lines[i])))
				i++
			}
			tables = append(tables, MarkdownTable{Headers: headers, Rows: rows})
			continue
		}
		i++
	}
	return tables
}

func isSeparatorLine(line string) bool {
	if line == "" {
		return false
	}
	norm := strings.TrimSpace(strings.ReplaceAll(line, "|", ""))
	return separatorLineRe.MatchString(norm)
}

func parseTableLine(line string) []string {
	parts := strings.Split(line, "|")
	var cells []string
	for idx, p := range parts {
		trimmed := strings.TrimSpace(p)
		if (idx == 0 && trimmed == "") || (idx == len(parts)-1 && trimmed == "") {
			continue
		}
		cells = append(cells, trimmed)
	}
	return cells
}

func normalizeHeader(val string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(val) {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			b.WriteRune('a')
		case 'é', 'è', 'ê', 'ë':
			b.WriteRune('e')
		case 'í', 'ì', 'î', 'ï':
			b.WriteRune('i')
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			b.WriteRune('o')
		case 'ú', 'ù', 'û', 'ü':
			b.WriteRune('u')
		case 'ç':
			b.WriteRune('c')
		default:
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func extractLabeledValue(content, label string) string {
	re := regexp.MustCompile(`(?im)^\*\*` + regexp.QuoteMeta(label) + `:\*\*\s*(.+)$`)
	m := re.FindStringSubmatch(content)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(m[1])
}

func parseSequenceFromCode(code string) int {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return 0
	}
	if n, err := strconv.Atoi(trimmed); err == nil && n >= 0 {
		return n
	}
	if m := trailingDigitsRe.FindStringSubmatch(trimmed); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

type CurrentStateParser struct {
	fs interfaces.IFileSystemRepository
}

func NewCurrentStateParser(fs interfaces.IFileSystemRepository) *CurrentStateParser {
	return &CurrentStateParser{fs: fs}
}

func (p *CurrentStateParser) Parse(filePath string) CurrentStateParserResult {
	if p.fs == nil || !p.fs.Exists(filePath) {
		return CurrentStateParserResult{}
	}
	content, err := p.fs.ReadFile(filePath)
	if err != nil {
		return CurrentStateParserResult{}
	}
	return p.ParseContent(content)
}

func (p *CurrentStateParser) ParseContent(content string) CurrentStateParserResult {
	items := p.extractItems(content)
	formalCount := 0
	counterMap := map[string]int{}
	for _, it := range items {
		if formalBacklogIDRe.MatchString(strings.ToUpper(strings.TrimSpace(it.ImmutableID))) {
			formalCount++
		}
		if it.DocumentType != "" && it.Nature != "" && it.InterventionType != "" {
			key := fmt.Sprintf("%s-%s-%s", it.DocumentType, it.Nature, it.InterventionType)
			if it.Sequence > counterMap[key] {
				counterMap[key] = it.Sequence
			}
		}
	}

	var keys []string
	for k := range counterMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var counters []ClassificationCounter
	for _, k := range keys {
		counters = append(counters, ClassificationCounter{Key: k, LastSequenceNumber: counterMap[k]})
	}

	sysName := extractLabeledValue(content, "Sistema")
	if sysName == "" {
		sysName = extractLabeledValue(content, "Projeto")
	}

	return CurrentStateParserResult{
		BacklogItems: items,
		Metadata: CurrentStateMetadata{
			SystemName:              sysName,
			ReferenceDate:           extractLabeledValue(content, "Data de referência"),
			SourceDescription:       extractLabeledValue(content, "Origem da consolidação"),
			TotalParsedItems:        len(items),
			TotalFormalBacklogItems: formalCount,
			ClassificationCounters:  counters,
		},
	}
}

func (p *CurrentStateParser) extractItems(content string) []entities.BacklogItem {
	tables := ExtractMarkdownTables(content)
	var target *MarkdownTable
	for idx := range tables {
		t := &tables[idx]
		hdr := map[string]int{}
		for i, h := range t.Headers {
			hdr[normalizeHeader(h)] = i
		}
		_, hasID := hdr["id"]
		_, hasDesc := hdr["descricao"]
		_, hasTags := hdr["tags"]
		_, hasAta := hdr["ata"]
		_, hasOrigin := hdr["origem"]
		_, hasDeliver := hdr["entrega"]
		_, hasStatus := hdr["status"]
		if hasID && hasDesc && hasTags && hasAta && hasOrigin && hasDeliver && hasStatus {
			target = t
			break
		}
	}
	if target == nil {
		return nil
	}

	hdr := map[string]int{}
	for i, h := range target.Headers {
		hdr[normalizeHeader(h)] = i
	}
	refDate := extractLabeledValue(content, "Data de referência")

	var items []entities.BacklogItem
	for _, row := range target.Rows {
		get := func(k string) string {
			idx, ok := hdr[k]
			if !ok || idx >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[idx])
		}
		code := get("id")
		desc := get("descricao")
		origin := get("origem")
		status := get("status")
		if IsEmptyCell(code) || desc == "" || origin == "" || status == "" {
			continue
		}

		docType := "current_state"
		itemRefDate := refDate
		nature := "FORMAL_BACKLOG"
		intervType := ""
		seq := parseSequenceFromCode(code)

		if m := formalBacklogIDRe.FindStringSubmatch(strings.ToUpper(code)); m != nil {
			docType = m[1]
			itemRefDate = m[2]
			nature = m[4]
			intervType = m[5]
			seq, _ = strconv.Atoi(m[6])
		}

		tagsNorm := normalizeAllowedTags(get("tags"))
		items = append(items, entities.BacklogItem{
			DocumentType:     docType,
			ReferenceDate:    itemRefDate,
			Nature:           nature,
			InterventionType: intervType,
			Sequence:         seq,
			ImmutableID:      code,
			Description:      desc,
			Tags:             tagsNorm,
			Ata:              get("ata"),
			Source:           origin,
			Deliver:          get("entrega"),
			Status:           status,
		})
	}
	return items
}

func normalizeAllowedTags(raw string) string {
	allowed := map[string]bool{"HOT": true, "PERF": true, "SEC": true, "MIG": true}
	seen := map[string]bool{}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		t := strings.ToUpper(strings.TrimSpace(part))
		if t != "" && allowed[t] && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return strings.Join(out, ", ")
}

type InitialUnderstandingParser struct {
	fs interfaces.IFileSystemRepository
}

func NewInitialUnderstandingParser(fs interfaces.IFileSystemRepository) *InitialUnderstandingParser {
	return &InitialUnderstandingParser{fs: fs}
}

func (p *InitialUnderstandingParser) Parse(filePath string) InitialUnderstandingParserResult {
	if p.fs == nil || !p.fs.Exists(filePath) {
		return InitialUnderstandingParserResult{}
	}
	content, err := p.fs.ReadFile(filePath)
	if err != nil {
		return InitialUnderstandingParserResult{}
	}

	tables := ExtractMarkdownTables(content)
	var target *MarkdownTable
	for idx := range tables {
		t := &tables[idx]
		hdr := map[string]int{}
		for i, h := range t.Headers {
			hdr[normalizeHeader(h)] = i
		}
		_, hasID := hdr["id"]
		_, hasType := hdr["tipo"]
		_, hasName := hdr["nome"]
		_, hasOrigin := hdr["origem"]
		_, hasS1 := hdr["statusinicial"]
		_, hasS2 := hdr["situacaoatual"]
		_, hasS3 := hdr["status"]
		if hasID && hasType && hasName && hasOrigin && (hasS1 || hasS2 || hasS3) {
			target = t
			break
		}
	}

	var items []entities.BacklogItem
	if target != nil {
		hdr := map[string]int{}
		for i, h := range target.Headers {
			hdr[normalizeHeader(h)] = i
		}
		statusKey := "status"
		if _, ok := hdr["statusinicial"]; ok {
			statusKey = "statusinicial"
		} else if _, ok := hdr["situacaoatual"]; ok {
			statusKey = "situacaoatual"
		}
		base := filepath.Base(filePath)
		for _, row := range target.Rows {
			get := func(k string) string {
				idx, ok := hdr[k]
				if !ok || idx >= len(row) {
					return ""
				}
				return strings.TrimSpace(row[idx])
			}
			code := get("id")
			tp := get("tipo")
			nm := get("nome")
			org := get("origem")
			st := get(statusKey)
			if IsEmptyCell(code) || tp == "" || nm == "" || org == "" || st == "" {
				continue
			}
			items = append(items, entities.BacklogItem{
				DocumentType:     base,
				Nature:           "INITIAL_UNDERSTANDING",
				InterventionType: tp,
				Sequence:         parseSequenceFromCode(code),
				ImmutableID:      code,
				Description:      nm,
				Source:           org,
				Status:           st,
			})
		}
	}

	sysName := extractLabeledValue(content, "Sistema")
	if sysName == "" {
		sysName = extractLabeledValue(content, "Projeto")
	}
	if sysName == "" {
		if m := h1ExtractRe.FindStringSubmatch(content); m != nil {
			sysName = strings.TrimSpace(m[1])
		}
	}

	return InitialUnderstandingParserResult{
		BacklogItems: items,
		Metadata: InitialUnderstandingMetadata{
			SystemName:       sysName,
			Objective:        extractLabeledValue(content, "Objetivo"),
			TotalParsedItems: len(items),
		},
	}
}
