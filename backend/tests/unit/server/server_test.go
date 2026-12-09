package server_test

import (
	"lastmiledelivery/backend/internal/server"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"lastmiledelivery/backend/internal/autenticazione"
	"lastmiledelivery/backend/internal/database"
	"lastmiledelivery/backend/internal/httpx"
	"lastmiledelivery/backend/internal/identita"
	"lastmiledelivery/backend/internal/interno"
)

var firmatarioTest = autenticazione.NuovoFirmatario([]byte("segreto-di-prova-lungo-almeno-32-caratteri"), time.Hour, 12*time.Hour)

// servizi sono i due microservizi avviati come due server HTTP separati, che si chiamano
// in rete (/interno con la chiave interna) come nel docker compose e in Kubernetes.
type servizi struct {
	utenti, spedizioni *httptest.Server
}

func serviziSenzaDatabase(t *testing.T, ammettiHeaderID bool) servizi {
	t.Helper()
	db, err := pgxpool.New(context.Background(), "postgres://x:x@127.0.0.1:1/x?connect_timeout=2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	cors, err := httpx.NuovoCORS("http://localhost:5173")
	if err != nil {
		t.Fatal(err)
	}
	cfg := server.Config{
		Firmatario: firmatarioTest, ServizioEmail: autenticazione.ServizioEmailLog{}, AmmettiHeaderID: ammettiHeaderID,
		CORS: cors, ChiaveInterna: "chiave-interna-di-prova",
	}

	// i due servizi si chiamano a vicenda: prima si avviano i server (così si conoscono gli
	// indirizzi), poi si creano i client e infine gli handler
	s := servizi{utenti: httptest.NewServer(nil), spedizioni: httptest.NewServer(nil)}
	t.Cleanup(s.utenti.Close)
	t.Cleanup(s.spedizioni.Close)
	versoUtenti := interno.NuovoClient("utenti", s.utenti.URL, cfg.ChiaveInterna, nil)
	versoSpedizioni := interno.NuovoClient("spedizioni", s.spedizioni.URL, cfg.ChiaveInterna, nil)
	gruppi, err := database.NuoviGruppi(map[int]*pgxpool.Pool{0: db}, versoUtenti)
	if err != nil {
		t.Fatal(err)
	}
	s.utenti.Config.Handler = server.NuovoUtenti(db, cfg, versoSpedizioni)
	s.spedizioni.Config.Handler = server.NuovoSpedizioni(gruppi, cfg, versoUtenti)
	return s
}

func chiama(t *testing.T, srv *httptest.Server, metodo, percorso, corpo string, header map[string]string) (int, http.Header, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(metodo, srv.URL+percorso, strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var j map[string]any
	json.NewDecoder(res.Body).Decode(&j)
	return res.StatusCode, res.Header, j
}

func TestSenzaIdentita401(t *testing.T) {
	s := serviziSenzaDatabase(t, true)
	if stato, _, _ := chiama(t, s.spedizioni, http.MethodPatch, "/api/spedizioni/1/stato", `{"stato":"ritirata"}`, nil); stato != http.StatusUnauthorized {
		t.Fatalf("atteso 401, ottenuto %d", stato)
	}
	if stato, _, _ := chiama(t, s.spedizioni, http.MethodGet, "/api/spedizioni", "", nil); stato != http.StatusUnauthorized {
		t.Fatalf("elenco senza identità: atteso 401, ottenuto %d", stato)
	}
	both := map[string]string{"X-Id-Corriere": "1", "X-Id-Cliente": "1"}
	if stato, _, _ := chiama(t, s.spedizioni, http.MethodPatch, "/api/spedizioni/1/stato", `{"stato":"ritirata"}`, both); stato != http.StatusBadRequest {
		t.Fatalf("con due identità: atteso 400, ottenuto %d", stato)
	}
}

func TestTokenBearer(t *testing.T) {
	s := serviziSenzaDatabase(t, false)
	token, _, err := firmatarioTest.Firma(9, identita.Richiedente{Ruolo: identita.Corriere, ID: 1, IDSede: 1, Sessione: "sessione-di-prova"})
	if err != nil {
		t.Fatal(err)
	}
	stato, _, _ := chiama(t, s.spedizioni, http.MethodGet, "/api/spedizioni", "", map[string]string{"Authorization": "Bearer " + token})
	if stato != http.StatusServiceUnavailable {
		t.Fatalf("token valido: la richiesta arriva al database (503 qui), ottenuto %d", stato)
	}
	for nome, h := range map[string]map[string]string{
		"header X-Id spenti":    {"X-Id-Corriere": "1"},
		"token manomesso":       {"Authorization": "Bearer " + token + "x"},
		"schema non Bearer":     {"Authorization": "Basic abc"},
		"token di altro server": {"Authorization": "Bearer " + tokenAltroSegreto(t)},
	} {
		stato, header, _ := chiama(t, s.spedizioni, http.MethodGet, "/api/spedizioni", "", h)
		if stato != http.StatusUnauthorized || header.Get("WWW-Authenticate") != "Bearer" {
			t.Errorf("%s: atteso 401 con WWW-Authenticate, ottenuto %d", nome, stato)
		}
	}
}

func tokenAltroSegreto(t *testing.T) string {
	t.Helper()
	altro := autenticazione.NuovoFirmatario([]byte("un-altro-segreto-lungo-almeno-32-caratteri"), time.Hour, 12*time.Hour)
	token, _, err := altro.Firma(9, identita.Richiedente{Ruolo: identita.Corriere, ID: 1, Sessione: "sessione-di-prova"})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// Le rotte /interno rispondono solo con la chiave interna: da fuori sembrano non esistere.
func TestRotteInterneSenzaChiave404(t *testing.T) {
	s := serviziSenzaDatabase(t, true)
	stato, _, _ := chiama(t, s.utenti, http.MethodPost, "/interno/risolvi", `{"sedi":[1]}`, nil)
	if stato != http.StatusNotFound {
		t.Fatalf("senza chiave: %d, atteso 404", stato)
	}
	stato, _, _ = chiama(t, s.utenti, http.MethodPost, "/interno/risolvi", `{"sedi":[1]}`,
		map[string]string{"X-Chiave-Interna": "sbagliata"})
	if stato != http.StatusNotFound {
		t.Fatalf("chiave sbagliata: %d, atteso 404", stato)
	}
}

// Il gateway del DEV (config/dev/gateway.conf) deve smistare i percorsi come l'Ingress
// (k8s/base/ingress.yaml): stessi percorsi al servizio spedizioni, al servizio utenti e al
// frontend, /interno chiuso. Se si cambia uno dei due file senza l'altro, il test fallisce.
func TestGatewayDevComeIngress(t *testing.T) {
	leggi := func(percorso string) string {
		b, err := os.ReadFile(percorso)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	ingress := map[string][]string{}
	var percorso string
	for _, riga := range strings.Split(leggi("../../../../k8s/base/ingress.yaml"), "\n") {
		if m := regexp.MustCompile(`^\s*- path:\s*(\S+)`).FindStringSubmatch(riga); m != nil {
			percorso = m[1]
		}
		if m := regexp.MustCompile(`name:\s*([a-z]+)-svc`).FindStringSubmatch(riga); m != nil && percorso != "" {
			ingress[m[1]] = append(ingress[m[1]], percorso)
			percorso = ""
		}
	}
	gateway := map[string][]string{}
	conf := leggi("../../../../config/dev/gateway.conf")
	for _, m := range regexp.MustCompile(`location\s+(?:~\s+\^)?(\S+)\s*\{[^}]*?proxy_pass\s+\$(\w+);`).FindAllStringSubmatch(conf, -1) {
		gateway[m[2]] = append(gateway[m[2]], m[1])
	}
	sort.Strings(ingress["spedizioni"])
	sort.Strings(gateway["spedizioni"])
	if len(ingress["spedizioni"]) == 0 || strings.Join(ingress["spedizioni"], " ") != strings.Join(gateway["spedizioni"], " ") {
		t.Fatalf("percorsi del servizio spedizioni diversi:\n  ingress: %v\n  gateway: %v", ingress["spedizioni"], gateway["spedizioni"])
	}
	for _, servizio := range []string{"utenti", "frontend"} {
		sort.Strings(ingress[servizio])
		sort.Strings(gateway[servizio])
		if len(ingress[servizio]) == 0 || strings.Join(ingress[servizio], " ") != strings.Join(gateway[servizio], " ") {
			t.Fatalf("percorsi di %s diversi:\n  ingress: %v\n  gateway: %v", servizio, ingress[servizio], gateway[servizio])
		}
	}
	if !regexp.MustCompile(`location /interno\s*\{\s*return 404;`).MatchString(conf) {
		t.Fatal("il gateway deve chiudere /interno, come l'Ingress che non lo espone")
	}
}
