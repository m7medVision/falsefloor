package honeypot

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"

	corazaconf "github.com/corazawaf/coraza-coreruleset/coraza/v3"
	crs "github.com/corazawaf/coraza-coreruleset/crs/v4"
	corazawaf "github.com/corazawaf/coraza/v3"
	"github.com/jcchavezs/mergefs"

	"github.com/m7medvision/falsefloor/internal/entity/sighting"
	record "github.com/m7medvision/falsefloor/internal/usecase/sighting/command"
)

type Gate struct {
	Next http.Handler
	WAF  corazawaf.WAF
	Log  record.Command
}

func Version() string {
	return crs.Version
}

func Load(path string) (corazawaf.WAF, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return corazawaf.NewWAF(corazawaf.NewWAFConfig().
		WithRootFS(mergefs.Merge(crs.FS, corazaconf.FS)).
		WithDirectives(string(text)).
		WithRequestBodyAccess())
}

func (g *Gate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.inspect(r)
	g.Next.ServeHTTP(w, r)
}

func (g *Gate) inspect(r *http.Request) {
	if g.WAF == nil {
		return
	}
	tx := g.WAF.NewTransaction()
	defer func() { _ = tx.Close() }()
	host, portText, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
		portText = "0"
	}
	port, _ := strconv.Atoi(portText)
	tx.ProcessConnection(host, port, "", 0)
	tx.ProcessURI(r.URL.RequestURI(), r.Method, r.Proto)
	for key, values := range r.Header {
		for _, value := range values {
			tx.AddRequestHeader(key, value)
		}
	}
	if r.Host != "" {
		tx.AddRequestHeader("Host", r.Host)
	}
	tx.ProcessRequestHeaders()
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	if len(body) > 0 {
		_, _, _ = tx.WriteRequestBody(body)
		_, _ = tx.ProcessRequestBody()
	}
	for _, matched := range tx.MatchedRules() {
		_ = g.Log.Record(sighting.Sighting{
			RuleID:   matched.Rule().ID(),
			Message:  matched.Message(),
			URI:      matched.URI(),
			ClientIP: matched.ClientIPAddress(),
		})
	}
}
