package honeypot

import "testing"

func TestApplyNoTagsPasses(t *testing.T) {
	if got := (Policy{Rules: Rules()}).Apply(nil); got.Kind != Pass {
		t.Fatalf("%+v", got)
	}
}

func TestProbeSentence(t *testing.T) {
	got := (Policy{Rules: Rules()}).Apply([]string{"probe"})
	if got.Status != 422 || got.Body != "Could not read that request." {
		t.Fatalf("%+v", got)
	}
}

func TestSQLInjectionSandbox(t *testing.T) {
	for _, tag := range []string{"attack-sqli", "OWASP_CRS/ATTACK-SQLI"} {
		got := (Policy{Rules: Rules()}).Apply([]string{tag})
		if got.Kind != Sandbox {
			t.Fatalf("%s %+v", tag, got)
		}
	}
}

func TestCommandInjectionSentence(t *testing.T) {
	got := (Policy{Rules: Rules()}).Apply([]string{"attack-rce"})
	if got.Status != 422 || got.Body != "Could not read that request." {
		t.Fatalf("%+v", got)
	}
}

func TestScannerNotFound(t *testing.T) {
	got := (Policy{Rules: Rules()}).Apply([]string{"attack-reputation-scanner"})
	if got.Status != 404 || got.Body != "Not found." {
		t.Fatalf("%+v", got)
	}
}

func TestOtherAttackSentence(t *testing.T) {
	got := (Policy{Rules: Rules()}).Apply([]string{"attack-xss"})
	if got.Status != 422 || got.Body != "Could not read that request." {
		t.Fatalf("%+v", got)
	}
}

func TestUnknownTagIs400(t *testing.T) {
	got := (Policy{Rules: Rules()}).Apply([]string{"language-php"})
	if got.Status != 400 || got.Body != "Could not read that request." {
		t.Fatalf("%+v", got)
	}
}

func TestProbeWinsOverSQLInjection(t *testing.T) {
	got := (Policy{Rules: Rules()}).Apply([]string{"probe", "attack-sqli"})
	if got.Kind != Sentence || got.Status != 422 {
		t.Fatalf("%+v", got)
	}
}
