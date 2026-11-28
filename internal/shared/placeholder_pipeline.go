package shared

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/mozaru/mede-cli/internal/domain/entities"
)

var (
	beginMarkerRe = regexp.MustCompile(`^<!-- BEGIN-([A-Z0-9_]+) -->$`)
	endMarkerRe   = regexp.MustCompile(`^<!-- END-([A-Z0-9_]+) -->$`)
	inlineBlockRe = regexp.MustCompile(`<!-- BEGIN-([A-Z0-9_]+) -->(.*?)<!-- END-([A-Z0-9_]+) -->`)
)

type PlaceholderBlock struct {
	Name           string
	StartLine      int
	EndLine        int
	InnerContent   string
	InnerLineCount int
}

type CompressionMapBlock struct {
	Name                string
	StartLineCompressed int
	EndLineCompressed   int
	Shrinkage           int
}

type CompressionMap struct {
	Blocks []CompressionMapBlock
}

func ExtractPlaceholderBlocks(content string) ([]PlaceholderBlock, error) {
	lines := strings.Split(content, "\n")
	var blocks []PlaceholderBlock
	type openEntry struct {
		name      string
		startLine int
	}
	var openStack []openEntry

	for i, raw := range lines {
		line := strings.TrimSuffix(raw, "\r")

		matches := inlineBlockRe.FindAllStringSubmatch(line, -1)
		hasInline := false
		for _, m := range matches {
			if m[1] == m[3] {
				hasInline = true
				blocks = append(blocks, PlaceholderBlock{
					Name:           m[1],
					StartLine:      i,
					EndLine:        i,
					InnerContent:   m[2],
					InnerLineCount: 0,
				})
			}
		}
		if hasInline {
			continue
		}

		if m := beginMarkerRe.FindStringSubmatch(line); m != nil {
			name := m[1]
			for _, s := range openStack {
				if s.name == name {
					return nil, fmt.Errorf("Bloco BEGIN-%s aninhado encontrado na linha %d", name, i)
				}
			}
			openStack = append(openStack, openEntry{name: name, startLine: i})
			continue
		}

		if m := endMarkerRe.FindStringSubmatch(line); m != nil {
			name := m[1]
			openIdx := -1
			for idx, s := range openStack {
				if s.name == name {
					openIdx = idx
					break
				}
			}
			if openIdx == -1 {
				return nil, fmt.Errorf("END-%s sem BEGIN correspondente na linha %d", name, i)
			}
			startLine := openStack[openIdx].startLine
			openStack = append(openStack[:openIdx], openStack[openIdx+1:]...)
			innerLines := lines[startLine+1 : i]
			blocks = append(blocks, PlaceholderBlock{
				Name:           name,
				StartLine:      startLine,
				EndLine:        i,
				InnerContent:   strings.Join(innerLines, "\n"),
				InnerLineCount: len(innerLines),
			})
		}
	}

	if len(openStack) > 0 {
		var names []string
		for _, s := range openStack {
			names = append(names, "BEGIN-"+s.name)
		}
		return nil, fmt.Errorf("Bloco(s) sem END correspondente: %s", strings.Join(names, ", "))
	}

	sort.Slice(blocks, func(i, j int) bool {
		return blocks[i].StartLine < blocks[j].StartLine
	})
	return blocks, nil
}

func CompressDocument(content string) (string, []PlaceholderBlock, error) {
	blocks, err := ExtractPlaceholderBlocks(content)
	if err != nil || len(blocks) == 0 {
		return content, blocks, err
	}

	lines := strings.Split(content, "\n")
	for i := len(blocks) - 1; i >= 0; i-- {
		blk := blocks[i]
		if blk.InnerLineCount == 0 && blk.StartLine == blk.EndLine {
			re := regexp.MustCompile(`<!-- BEGIN-` + regexp.QuoteMeta(blk.Name) + ` -->.*?<!-- END-` + regexp.QuoteMeta(blk.Name) + ` -->`)
			lines[blk.StartLine] = re.ReplaceAllString(lines[blk.StartLine], fmt.Sprintf("<!-- BEGIN-%s -->##%s##<!-- END-%s -->", blk.Name, blk.Name, blk.Name))
		} else {
			placeholder := fmt.Sprintf("##%s##", blk.Name)
			newLines := make([]string, 0, len(lines)-blk.InnerLineCount+1)
			newLines = append(newLines, lines[:blk.StartLine+1]...)
			newLines = append(newLines, placeholder)
			newLines = append(newLines, lines[blk.StartLine+1+blk.InnerLineCount:]...)
			lines = newLines
		}
	}

	return strings.Join(lines, "\n"), blocks, nil
}

func BuildCompressionMap(blocks []PlaceholderBlock) CompressionMap {
	acc := 0
	var out []CompressionMapBlock
	for _, b := range blocks {
		shrink := b.InnerLineCount - 1
		if shrink < 0 {
			shrink = 0
		}
		startC := b.StartLine - acc
		endC := b.EndLine - acc - shrink
		acc += shrink
		out = append(out, CompressionMapBlock{
			Name:                b.Name,
			StartLineCompressed: startC,
			EndLineCompressed:   endC,
			Shrinkage:           shrink,
		})
	}
	return CompressionMap{Blocks: out}
}

func TransformDiffCoordinates(chunks []entities.ChunkModel, cmap CompressionMap) []entities.ChunkModel {
	if len(cmap.Blocks) == 0 {
		return chunks
	}
	hunkRe := regexp.MustCompile(`@@ -(\d+)((?:,\d+)?) \+(\d+)((?:,\d+)?) @@`)
	out := make([]entities.ChunkModel, len(chunks))
	for i, c := range chunks {
		out[i] = c
		m := hunkRe.FindStringSubmatch(c.Location)
		if m == nil {
			continue
		}
		oldStart, _ := strconv.Atoi(m[1])
		oldCount := m[2]
		newStart, _ := strconv.Atoi(m[3])
		newCount := m[4]

		offset := 0
		for _, blk := range cmap.Blocks {
			if blk.StartLineCompressed+1 < oldStart {
				offset += blk.Shrinkage
			}
		}
		out[i].Location = fmt.Sprintf("@@ -%d%s +%d%s @@", oldStart+offset, oldCount, newStart+offset, newCount)
	}
	return out
}

type DeterministicBuildOptions struct {
	ProjectID                    int64
	Config                       *entities.MedeConfigModel
	CycleNumber                  int
	ReferenceDate                string
	PreviousCurrentStateFilePath string
}

func BuildDeterministicContent(docAfterLLM string, opts DeterministicBuildOptions, builder *PromptPlaceholderBuilder) string {
	blocks, err := ExtractPlaceholderBlocks(docAfterLLM)
	if err != nil || len(blocks) == 0 {
		return docAfterLLM
	}

	all := builder.BuildAll(opts.ProjectID, opts.PreviousCurrentStateFilePath, &PlaceholderContext{
		Config:        opts.Config,
		CycleNumber:   opts.CycleNumber,
		ReferenceDate: opts.ReferenceDate,
	})

	lines := strings.Split(strings.ReplaceAll(docAfterLLM, "\r\n", "\n"), "\n")
	for i := len(blocks) - 1; i >= 0; i-- {
		blk := blocks[i]
		val, ok := all["##"+blk.Name+"##"]
		if !ok {
			continue
		}
		if blk.StartLine == blk.EndLine {
			re := regexp.MustCompile(`<!-- BEGIN-` + regexp.QuoteMeta(blk.Name) + ` -->.*?<!-- END-` + regexp.QuoteMeta(blk.Name) + ` -->`)
			lines[blk.StartLine] = re.ReplaceAllString(lines[blk.StartLine], fmt.Sprintf("<!-- BEGIN-%s -->%s<!-- END-%s -->", blk.Name, val, blk.Name))
		} else {
			replacement := strings.Split(val, "\n")
			newLines := make([]string, 0, len(lines)-blk.InnerLineCount+len(replacement))
			newLines = append(newLines, lines[:blk.StartLine+1]...)
			newLines = append(newLines, replacement...)
			newLines = append(newLines, lines[blk.StartLine+1+blk.InnerLineCount:]...)
			lines = newLines
		}
	}
	return strings.Join(lines, "\n")
}
