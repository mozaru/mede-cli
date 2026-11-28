package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func TestOutputJSONPresenter(t *testing.T) {
	var buf bytes.Buffer
	SetOutputWriter(&buf)
	defer SetOutputWriter(nil)

	SetOutputJSON(true)
	defer SetOutputJSON(false)

	PrintResult("ok text", map[string]string{"status": "OPEN"})
	var resp struct {
		OK     bool              `json:"ok"`
		Output map[string]string `json:"output"`
	}
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal json output: %v", err)
	}
	if !resp.OK || resp.Output["status"] != "OPEN" {
		t.Fatalf("unexpected json output: %+v", resp)
	}

	buf.Reset()
	PrintError(errors.New("boom"))
	var errResp struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal error json: %v", err)
	}
	if errResp.OK || errResp.Error != "boom" {
		t.Fatalf("unexpected error json: %+v", errResp)
	}
}
