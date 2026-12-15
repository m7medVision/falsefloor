package detector

import (
	"os"

	corazaconf "github.com/corazawaf/coraza-coreruleset/coraza/v3"
	crs "github.com/corazawaf/coraza-coreruleset/crs/v4"
	corazawaf "github.com/corazawaf/coraza/v3"
	"github.com/jcchavezs/mergefs"

	entity "honeypot_golang/internal/entity/honeypot"
)

const sqliTag = "attack-sqli"

type Detector struct {
	waf corazawaf.WAF
}

func Version() string {
	return crs.Version
}

func Load(path string) (*Detector, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	waf, err := corazawaf.NewWAF(corazawaf.NewWAFConfig().
		WithRootFS(mergefs.Merge(crs.FS, corazaconf.FS)).
		WithDirectives(string(text)))
	if err != nil {
		return nil, err
	}
	return &Detector{waf: waf}, nil
}

func (d *Detector) Detect(input string) ([]entity.Match, error) {
	tx := d.waf.NewTransaction()
	defer func() { _ = tx.Close() }()
	tx.ProcessURI("/", "GET", "HTTP/1.1")
	tx.AddGetRequestArgument("q", input)
	tx.ProcessRequestHeaders()
	if _, err := tx.ProcessRequestBody(); err != nil {
		return nil, err
	}
	var matches []entity.Match
	for _, matched := range tx.MatchedRules() {
		if !hasTag(matched.Rule().Tags(), sqliTag) {
			continue
		}
		matches = append(matches, entity.Match{
			RuleID:  matched.Rule().ID(),
			Message: matched.Message(),
		})
	}
	return matches, nil
}

func hasTag(tags []string, want string) bool {
	for _, tag := range tags {
		if tag == want {
			return true
		}
	}
	return false
}
