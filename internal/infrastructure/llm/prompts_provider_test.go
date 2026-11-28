package llm

import (
	"strings"
	"testing"
)

func TestLoadPromptSetEmbedded(t *testing.T) {
	for _, lang := range []string{"pt-BR", "en-US"} {
		ps, err := LoadPromptSet("", lang)
		if err != nil {
			t.Fatalf("LoadPromptSet(%s) failed: %v", lang, err)
		}
		if strings.TrimSpace(ps.DiffRules) == "" {
			t.Fatalf("empty DiffRules for %s", lang)
		}
		for _, key := range []string{
			"readme", "initialUnderstanding", "meeting", "architecturalDecisions",
			"systemMaintenanceSpecifications", "deliveryLog", "functionalRequirements",
			"nonFunctionalRequirements", "dataModel", "timeline", "scopeAndVision",
			"currentState", "extractBacklog",
		} {
			sys := ps.System[key]
			usr := ps.User[key]
			if strings.TrimSpace(sys) == "" || strings.TrimSpace(usr) == "" {
				t.Fatalf("missing prompt for %s/%s", lang, key)
			}
			if strings.Contains(sys, "{{DIFF_RULES}}") || strings.Contains(sys, "{{TEMPLATE}}") {
				t.Fatalf("unresolved placeholder in %s/%s system prompt", lang, key)
			}
		}
	}
}
