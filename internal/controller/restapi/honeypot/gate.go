package honeypot

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"

	corazaconf "github.com/corazawaf/coraza-coreruleset/coraza/v3"
	crs "github.com/corazawaf/coraza-coreruleset/crs/v4"
	corazawaf "github.com/corazawaf/coraza/v3"
	"github.com/jcchavezs/mergefs"

	entity "honeypot_golang/internal/entity/honeypot"
	"honeypot_golang/internal/entity/sighting"
	usecase "honeypot_golang/internal/usecase/honeypot"
	record "honeypot_golang/internal/usecase/sighting/command"
)

type Gate struct {
	Next   http.Handler
	WAF    corazawaf.WAF
	Answer usecase.Answer
	Routes map[string]usecase.Policy
	Log    record.Command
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
	policy, ok := lookup(r.Method, r.URL.Path, g.Routes)
	if !ok {
		g.Next.ServeHTTP(w, r)
		return
	}
	if r.Method == http.MethodPost && r.URL.Path == "/login" {
		g.login(w, r, policy)
		return
	}
	if id, ok := sessionID(r); ok {
		out, err := g.Answer.Run(r.Context(), id, nil, policy)
		if err == nil && out.Kind == entity.Sandbox && len(out.Docs) > 0 {
			writeDocs(w, out.Docs)
			return
		}
	}
	tags := g.inspect(w, r)
	id, _ := sessionID(r)
	out, err := g.Answer.Run(r.Context(), id, tags, policy)
	if err != nil {
		http.Error(w, "Could not read that request.", http.StatusUnprocessableEntity)
		return
	}
	write(w, r, g.Next, out)
}

func (g *Gate) login(w http.ResponseWriter, r *http.Request, policy usecase.Policy) {
	username := usernameOf(r)
	person, err := g.Answer.People.Open(r.Context(), username)
	if err != nil {
		http.Error(w, "Could not read that request.", http.StatusUnprocessableEntity)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: strconv.FormatInt(person.ID, 10)})
	if !person.Attribute {
		out, err := g.Answer.Login(r.Context(), username, nil, policy)
		if err != nil {
			http.Error(w, "Could not read that request.", http.StatusUnprocessableEntity)
			return
		}
		writeDocs(w, out.Docs)
		return
	}
	tags := g.inspect(w, r)
	out, err := g.Answer.Login(r.Context(), username, tags, policy)
	if err != nil {
		http.Error(w, "Could not read that request.", http.StatusUnprocessableEntity)
		return
	}
	if out.Kind == entity.Pass {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"session":"` + strconv.FormatInt(person.ID, 10) + `"}`))
		return
	}
	write(w, r, g.Next, out)
}

func (g *Gate) inspect(w http.ResponseWriter, r *http.Request) []string {
	if g.WAF == nil {
		return nil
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
	var tags []string
	for _, matched := range tx.MatchedRules() {
		tags = append(tags, matched.Rule().Tags()...)
		_ = g.Log.Record(sighting.Sighting{
			RuleID:   matched.Rule().ID(),
			Message:  matched.Message(),
			URI:      matched.URI(),
			ClientIP: matched.ClientIPAddress(),
		})
	}
	return tags
}

func write(w http.ResponseWriter, r *http.Request, next http.Handler, out usecase.Output) {
	switch out.Kind {
	case entity.Sandbox:
		writeDocs(w, out.Docs)
	case entity.Sentence:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(out.Status)
		_, _ = io.WriteString(w, out.Body)
	default:
		next.ServeHTTP(w, r)
	}
}

func writeDocs(w http.ResponseWriter, docs []string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("["))
	for i, doc := range docs {
		if i > 0 {
			_, _ = w.Write([]byte(","))
		}
		_, _ = w.Write([]byte(doc))
	}
	_, _ = w.Write([]byte("]"))
}

func usernameOf(r *http.Request) string {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	var payload struct {
		Username string `json:"username"`
	}
	_ = json.Unmarshal(body, &payload)
	return payload.Username
}

func sessionID(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" || cookie.Value == "decoy" {
		return 0, false
	}
	id, err := strconv.ParseInt(cookie.Value, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func lookup(method, path string, routes map[string]usecase.Policy) (usecase.Policy, bool) {
	if policy, ok := routes[method+" "+path]; ok {
		return policy, true
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 2 && parts[0] == "staff" && numeric(parts[1]) {
		policy, ok := routes[method+" /staff/{id}"]
		return policy, ok
	}
	if len(parts) == 3 && parts[0] == "staff" && numeric(parts[1]) {
		policy, ok := routes[method+" /staff/{id}/"+parts[2]]
		return policy, ok
	}
	return usecase.Policy{}, false
}

func numeric(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
