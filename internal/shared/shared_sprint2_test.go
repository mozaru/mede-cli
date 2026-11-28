package shared

import (
	"strings"
	"testing"

	"github.com/mozaru/mede-cli/internal/domain/entities"
)

func TestDiffParseApplyGenerate(t *testing.T) {
	orig := "line1\nline2\nline3\nline4"
	updated := "line1\nline2-mod\nline3\nline4\nline5"

	chunks := GenerateDiff(orig, updated)
	if len(chunks) == 0 {
		t.Fatal("expected generated diff chunks")
	}

	raw := chunks[0].Location + "\n" + chunks[0].Content
	parsed := ParseDiff(raw)
	validated, err := ValidateDiffChunks(parsed)
	if err != nil || len(validated) != len(chunks) {
		t.Fatalf("ParseDiff/ValidateDiffChunks failed: %v", err)
	}

	cur := orig
	offset := 0
	for _, c := range validated {
		c.Offset = offset
		res := ApplyDiff(cur, c)
		offset += res.AddedCount - res.RemovedCount
		cur = res.NewContent
	}
	if cur != updated {
		t.Fatalf("expected %q, got %q", updated, cur)
	}
}

func TestBeginEndCompressionAndTransform(t *testing.T) {
	doc := strings.Join([]string{
		"# Titulo",
		"<!-- BEGIN-TABELA_SITUACAO_ATUAL -->",
		"| ID | Desc |",
		"| --- | --- |",
		"| DEI-1 | Item 1 |",
		"| DEI-2 | Item 2 |",
		"<!-- END-TABELA_SITUACAO_ATUAL -->",
		"## Secao Final",
		"Texto antigo",
	}, "\n")

	compressed, blocks, err := CompressDocument(doc)
	if err != nil {
		t.Fatalf("CompressDocument failed: %v", err)
	}
	if len(blocks) != 1 || blocks[0].InnerLineCount != 4 {
		t.Fatalf("unexpected blocks: %+v", blocks)
	}
	if !strings.Contains(compressed, "##TABELA_SITUACAO_ATUAL##") {
		t.Fatalf("expected placeholder in compressed doc: %s", compressed)
	}

	cmap := BuildCompressionMap(blocks)
	// Edit at line 6 in compressed doc (Texto antigo) -> maps to line 9 in original
	chunks := []entities.ChunkModel{
		{Index: 1, Location: "@@ -6,1 +6,1 @@", Content: "-Texto antigo\n+Texto novo"},
	}
	transformed := TransformDiffCoordinates(chunks, cmap)
	if transformed[0].Location != "@@ -9,1 +9,1 @@" {
		t.Fatalf("expected @@ -9,1 +9,1 @@, got %s", transformed[0].Location)
	}

	res := ApplyDiff(doc, transformed[0])
	if !strings.Contains(res.NewContent, "Texto novo") {
		t.Fatalf("transformed diff did not apply: %s", res.NewContent)
	}
}

func TestCurrentStateParser(t *testing.T) {
	md := `# Situação Atual

**Sistema:** MeuSistema
**Data de referência:** 2026-11-28

| ID | Descrição | Tags | Ata | Origem | Entrega | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DEI-20261128-001-RF-BLI-0001 | Login | SEC | ata-001 | entendimento-inicial | leg-001 | Concluído |
`
	parser := NewCurrentStateParser(nil)
	res := parser.ParseContent(md)
	if res.Metadata.SystemName != "MeuSistema" || len(res.BacklogItems) != 1 {
		t.Fatalf("unexpected parse result: %+v", res)
	}
	if res.BacklogItems[0].ImmutableID != "DEI-20261128-001-RF-BLI-0001" {
		t.Fatalf("unexpected ID: %s", res.BacklogItems[0].ImmutableID)
	}
}
