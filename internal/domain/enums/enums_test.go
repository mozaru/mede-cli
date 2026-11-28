package enums

import "testing"

func TestNormalizeStatus(t *testing.T) {
	cases := map[string]string{
		"Concluído":               "concluido",
		"  CONCLUIDO ":            "concluido",
		"done":                    "concluido",
		"concluded":               "concluido",
		"Em andamento":            "em andamento",
		"in_progress":             "em andamento",
		"in progress":             "em andamento",
		"Pendente":                "pendente",
		"pending":                 "pendente",
		"Aguardando":              "aguardando",
		"waiting":                 "aguardando",
		"Aguardando formalização": "aguardando formalizacao",
		"Cancelado":               "cancelado",
		"canceled":                "cancelado",
		"cancelled":               "cancelado",
		"Esclarecido":             "esclarecido",
		"clarified":               "esclarecido",
		"CustomStatus":            "customstatus",
	}
	for in, want := range cases {
		if got := NormalizeStatus(in); got != want {
			t.Errorf("NormalizeStatus(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAllowedMaps(t *testing.T) {
	for _, n := range []string{"RF", "NF", "RN", "UX", "OP", "AR"} {
		if !AllowedNatures[n] {
			t.Errorf("expected AllowedNatures[%q] to be true", n)
		}
	}
	for _, it := range []string{"BLI", "COR", "AJU", "EVO"} {
		if !AllowedInterventionTypes[it] {
			t.Errorf("expected AllowedInterventionTypes[%q] to be true", it)
		}
	}
}
