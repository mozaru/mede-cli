package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

var (
	outputMu     sync.RWMutex
	outputJSON   bool
	outputWriter io.Writer = os.Stdout
)

func SetOutputJSON(enabled bool) {
	outputMu.Lock()
	defer outputMu.Unlock()
	outputJSON = enabled
}

func IsOutputJSON() bool {
	outputMu.RLock()
	defer outputMu.RUnlock()
	return outputJSON
}

func SetOutputWriter(w io.Writer) {
	outputMu.Lock()
	defer outputMu.Unlock()
	if w == nil {
		outputWriter = os.Stdout
		return
	}
	outputWriter = w
}

type jsonEnvelope struct {
	OK     bool   `json:"ok"`
	Output any    `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

func PrintResult(text string, structured ...any) {
	outputMu.RLock()
	asJSON := outputJSON
	w := outputWriter
	outputMu.RUnlock()

	if asJSON {
		var payload any = text
		if len(structured) > 0 && structured[0] != nil {
			payload = structured[0]
		}
		b, _ := json.Marshal(jsonEnvelope{OK: true, Output: payload})
		_, _ = fmt.Fprintln(w, string(b))
		return
	}
	if text != "" {
		_, _ = fmt.Fprintln(w, text)
	}
}

func PrintError(err error) {
	outputMu.RLock()
	asJSON := outputJSON
	w := outputWriter
	outputMu.RUnlock()

	msg := "Erro desconhecido"
	if err != nil {
		msg = err.Error()
	}

	if asJSON {
		b, _ := json.Marshal(jsonEnvelope{OK: false, Error: msg})
		_, _ = fmt.Fprintln(w, string(b))
		return
	}
	_, _ = fmt.Fprintf(os.Stderr, "Erro: %s\n", msg)
}
