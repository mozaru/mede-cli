package shared

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/mozaru/mede-cli/internal/domain/entities"
)

var (
	hunkHeaderRe      = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)
	hunkHeaderSplitRe = regexp.MustCompile(`(?m)^@@`)
)

func cleanHunkLines(lines []string) []string {
	var valid []string
	for _, line := range lines {
		if line == "" || strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") || strings.HasPrefix(line, " ") || strings.HasPrefix(line, `\`) {
			valid = append(valid, line)
		} else {
			break
		}
	}
	for len(valid) > 0 && valid[len(valid)-1] == "" {
		valid = valid[:len(valid)-1]
	}
	return valid
}

// ParseDiff parses unified diff hunks returned by an LLM (handling bare "@@"
// or missing hunk headers when ---/+++ blocks are present).
func ParseDiff(value string) []entities.ChunkModel {
	var resp []entities.ChunkModel
	locs := hunkHeaderSplitRe.FindAllStringIndex(value, -1)
	if len(locs) > 0 {
		for idx, loc := range locs {
			start := loc[0]
			end := len(value)
			if idx+1 < len(locs) {
				end = locs[idx+1][0]
			}
			part := strings.TrimSpace(value[start:end])
			if !strings.HasPrefix(part, "@@") {
				continue
			}
			lines := strings.Split(strings.ReplaceAll(part, "\r\n", "\n"), "\n")
			location := strings.TrimSpace(lines[0])
			cleanLines := cleanHunkLines(lines[1:])
			content := strings.Join(cleanLines, "\n")

			if !hunkHeaderRe.MatchString(location) && location == "@@" {
				added := 0
				for _, l := range cleanLines {
					if strings.HasPrefix(l, "+") {
						added++
					}
				}
				location = fmt.Sprintf("@@ -0,0 +1,%d @@", added)
			}

			if strings.TrimSpace(content) != "" {
				resp = append(resp, entities.ChunkModel{
					Index:    len(resp) + 1,
					Offset:   0,
					Location: location,
					Content:  content,
				})
			}
		}
	}

	if len(resp) == 0 {
		lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
		var rawLines []string
		inContent := false
		for _, line := range lines {
			if line == "---" || strings.HasPrefix(line, "--- ") || line == "+++" || strings.HasPrefix(line, "+++ ") {
				inContent = true
				continue
			}
			if inContent {
				rawLines = append(rawLines, line)
			}
		}
		cleaned := cleanHunkLines(rawLines)
		if len(cleaned) > 0 {
			added := 0
			for _, l := range cleaned {
				if strings.HasPrefix(l, "+") {
					added++
				}
			}
			resp = append(resp, entities.ChunkModel{
				Index:    1,
				Offset:   0,
				Location: fmt.Sprintf("@@ -0,0 +1,%d @@", added),
				Content:  strings.Join(cleaned, "\n"),
			})
		}
	}

	return resp
}

// ValidateDiffChunks verifies that every parsed chunk has a valid unified diff hunk header.
func ValidateDiffChunks(chunks []entities.ChunkModel) ([]entities.ChunkModel, error) {
	var issues []string
	for i, c := range chunks {
		if c.Index <= 0 {
			issues = append(issues, fmt.Sprintf("  - chunk #%d.index: deve ser positivo", i))
		}
		if !hunkHeaderRe.MatchString(c.Location) {
			issues = append(issues, fmt.Sprintf("  - chunk #%d.location: cabeçalho de hunk inválido (esperado '@@ -a,b +c,d @@')", i))
		}
	}
	if len(issues) > 0 {
		return nil, fmt.Errorf("Resposta da LLM com diff malformado:\n%s", strings.Join(issues, "\n"))
	}
	return chunks, nil
}

type ChunkApplyResult struct {
	RemovedCount int
	AddedCount   int
	CurrentLine  int
	NewContent   string
}

// ApplyDiff applies a single ChunkModel onto content using its 1-based line location and offset.
func ApplyDiff(content string, chunk entities.ChunkModel) ChunkApplyResult {
	m := hunkHeaderRe.FindStringSubmatch(chunk.Location)
	if m == nil {
		return ChunkApplyResult{NewContent: content}
	}
	startOld, _ := strconv.Atoi(m[1])
	startOld += chunk.Offset

	hunkLines := strings.Split(strings.ReplaceAll(chunk.Content, "\r\n", "\n"), "\n")
	removedCount := 0
	addedCount := 0
	for _, l := range hunkLines {
		if strings.HasPrefix(l, "-") || strings.HasPrefix(l, " ") {
			removedCount++
		}
		if strings.HasPrefix(l, "+") || strings.HasPrefix(l, " ") {
			addedCount++
		}
	}

	normContent := strings.ReplaceAll(content, "\r\n", "\n")
	var origLines []string
	if normContent == "" {
		origLines = []string{}
	} else {
		origLines = strings.Split(normContent, "\n")
	}

	// Insertion point (0-based)
	pos := 0
	if startOld > 0 {
		pos = startOld - 1
	}
	if pos > len(origLines) {
		pos = len(origLines)
	}

	// Verify/locate exact match if offset shifted slightly (fuzzy +/- 3 lines)
	var expectedOld []string
	var replacement []string
	for _, l := range hunkLines {
		if strings.HasPrefix(l, `\`) {
			continue
		}
		if strings.HasPrefix(l, "-") {
			expectedOld = append(expectedOld, l[1:])
		} else if strings.HasPrefix(l, "+") {
			replacement = append(replacement, l[1:])
		} else if strings.HasPrefix(l, " ") {
			expectedOld = append(expectedOld, l[1:])
			replacement = append(replacement, l[1:])
		} else if l == "" {
			// trailing empty context line
			expectedOld = append(expectedOld, "")
			replacement = append(replacement, "")
		}
	}

	matchPos := pos
	if len(expectedOld) > 0 {
		if !slicesEqual(origLines, matchPos, expectedOld) {
			found := false
			for delta := 1; delta <= 5; delta++ {
				if matchPos+delta+len(expectedOld) <= len(origLines) && slicesEqual(origLines, matchPos+delta, expectedOld) {
					matchPos += delta
					found = true
					break
				}
				if matchPos-delta >= 0 && matchPos-delta+len(expectedOld) <= len(origLines) && slicesEqual(origLines, matchPos-delta, expectedOld) {
					matchPos -= delta
					found = true
					break
				}
			}
			if !found {
				return ChunkApplyResult{
					RemovedCount: removedCount,
					AddedCount:   addedCount,
					CurrentLine:  startOld,
					NewContent:   content,
				}
			}
		}
	}

	var out []string
	out = append(out, origLines[:matchPos]...)
	out = append(out, replacement...)
	if matchPos+len(expectedOld) <= len(origLines) {
		out = append(out, origLines[matchPos+len(expectedOld):]...)
	}

	return ChunkApplyResult{
		RemovedCount: removedCount,
		AddedCount:   addedCount,
		CurrentLine:  startOld,
		NewContent:   strings.Join(out, "\n"),
	}
}

func slicesEqual(haystack []string, start int, needle []string) bool {
	if start < 0 || start+len(needle) > len(haystack) {
		return false
	}
	for i := range needle {
		if haystack[start+i] != needle[i] {
			return false
		}
	}
	return true
}

type diffOp struct {
	kind byte // ' ', '-', '+'
	line string
}

// GenerateDiff computes unified diff hunks between contentOld and contentNew.
func GenerateDiff(contentOld, contentNew string) []entities.ChunkModel {
	if contentOld == contentNew {
		return nil
	}
	normOld := strings.ReplaceAll(contentOld, "\r\n", "\n")
	normNew := strings.ReplaceAll(contentNew, "\r\n", "\n")

	var oldLines, newLines []string
	if normOld != "" {
		oldLines = strings.Split(normOld, "\n")
	}
	if normNew != "" {
		newLines = strings.Split(normNew, "\n")
	}

	ops := computeLCSDiff(oldLines, newLines)
	if len(ops) == 0 {
		return nil
	}

	const contextLines = 3
	type rawHunk struct {
		oldStart int
		oldCount int
		newStart int
		newCount int
		lines    []string
	}

	var changeIndices []int
	for i, op := range ops {
		if op.kind != ' ' {
			changeIndices = append(changeIndices, i)
		}
	}
	if len(changeIndices) == 0 {
		return nil
	}

	// Group nearby changes into hunks with up to 3 lines of context
	type span struct{ start, end int }
	var spans []span
	curStart := max(0, changeIndices[0]-contextLines)
	curEnd := min(len(ops)-1, changeIndices[0]+contextLines)
	for _, idx := range changeIndices[1:] {
		s := max(0, idx-contextLines)
		e := min(len(ops)-1, idx+contextLines)
		if s <= curEnd+1 {
			curEnd = e
		} else {
			spans = append(spans, span{curStart, curEnd})
			curStart, curEnd = s, e
		}
	}
	spans = append(spans, span{curStart, curEnd})

	var chunks []entities.ChunkModel
	for i, sp := range spans {
		oldLine := 1
		newLine := 1
		for k := 0; k < sp.start; k++ {
			if ops[k].kind == ' ' || ops[k].kind == '-' {
				oldLine++
			}
			if ops[k].kind == ' ' || ops[k].kind == '+' {
				newLine++
			}
		}

		oldCount := 0
		newCount := 0
		var hunkLines []string
		for k := sp.start; k <= sp.end; k++ {
			op := ops[k]
			hunkLines = append(hunkLines, fmt.Sprintf("%c%s", op.kind, op.line))
			if op.kind == ' ' || op.kind == '-' {
				oldCount++
			}
			if op.kind == ' ' || op.kind == '+' {
				newCount++
			}
		}

		if oldCount == 0 {
			oldLine = 0
		}
		if newCount == 0 {
			newLine = 0
		}

		chunks = append(chunks, entities.ChunkModel{
			Index:    i + 1,
			Offset:   0,
			Location: fmt.Sprintf("@@ -%d,%d +%d,%d @@", oldLine, oldCount, newLine, newCount),
			Content:  strings.Join(hunkLines, "\n"),
		})
	}

	return chunks
}

func computeLCSDiff(a, b []string) []diffOp {
	n, m := len(a), len(b)
	// Trim common prefix/suffix for O(N*M) efficiency on large docs
	prefix := 0
	for prefix < n && prefix < m && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < (n-prefix) && suffix < (m-prefix) && a[n-1-suffix] == b[m-1-suffix] {
		suffix++
	}

	var ops []diffOp
	for i := 0; i < prefix; i++ {
		ops = append(ops, diffOp{' ', a[i]})
	}

	aMid := a[prefix : n-suffix]
	bMid := b[prefix : m-suffix]
	na, nb := len(aMid), len(bMid)

	dp := make([][]int, na+1)
	for i := range dp {
		dp[i] = make([]int, nb+1)
	}
	for i := na - 1; i >= 0; i-- {
		for j := nb - 1; j >= 0; j-- {
			if aMid[i] == bMid[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	i, j := 0, 0
	for i < na && j < nb {
		if aMid[i] == bMid[j] {
			ops = append(ops, diffOp{' ', aMid[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, diffOp{'-', aMid[i]})
			i++
		} else {
			ops = append(ops, diffOp{'+', bMid[j]})
			j++
		}
	}
	for i < na {
		ops = append(ops, diffOp{'-', aMid[i]})
		i++
	}
	for j < nb {
		ops = append(ops, diffOp{'+', bMid[j]})
		j++
	}

	for k := n - suffix; k < n; k++ {
		ops = append(ops, diffOp{' ', a[k]})
	}

	return ops
}

var (
	h1LineRe       = regexp.MustCompile(`^#\s+\S`)
	numberedSecRe  = regexp.MustCompile(`^##\s+\d+\.`)
)

// CollapseDuplicateRootDocumentAppend prevents duplicated root documents when
// an LLM appends the full document instead of patching sections.
func CollapseDuplicateRootDocumentAppend(content string) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	firstHeadingIdx := -1
	for i, l := range lines {
		if h1LineRe.MatchString(strings.TrimSpace(l)) {
			firstHeadingIdx = i
			break
		}
	}
	if firstHeadingIdx == -1 {
		return content
	}

	rootHeading := strings.TrimSpace(lines[firstHeadingIdx])
	dupIdx := -1
	for i := firstHeadingIdx + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == rootHeading {
			dupIdx = i
			break
		}
	}
	if dupIdx == -1 {
		return content
	}

	appended := lines[dupIdx:]
	numbered := 0
	for _, l := range appended {
		if numberedSecRe.MatchString(strings.TrimSpace(l)) {
			numbered++
		}
	}
	if len(appended) < 15 || numbered < 2 {
		return content
	}

	res := strings.TrimRight(strings.Join(appended, "\n"), " \t\r\n")
	if strings.HasSuffix(content, "\n") {
		res += "\n"
	}
	return res
}
