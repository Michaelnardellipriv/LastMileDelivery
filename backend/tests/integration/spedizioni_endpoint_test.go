//go:build integration

package integration

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type fixture struct {
	url string
	// i due database dei microservizi: globale (utenti, sedi, indirizzi) e spedizioni
	db               *pgxpool.Pool
	sped             *pgxpool.Pool
	suffisso         string
	idOperatore      int64
	idCorriere1      int64
	idCorriere2      int64
	idMittente       int64
	idDestinatario   int64
	idRitiro         int64
	idConsegna       int64
	idAltro          int64
	idAmministratore int64
	idCorrierePos    int64
	idCorriereFermo  int64
	// la sede della fixture (Trento) e un'altra sede (Bolzano) con il suo operatore,
	// il suo corriere e un suo indirizzo, per provare che le sedi non si vedono
	// nazione della fixture: solo lettere, perché il backend rifiuta le cifre nei luoghi
	nazione          string
	idSede           int64
	idSedeAltra      int64
	idOperatoreAltro int64
	idCorriereAltro  int64
	idIndirizzoAltro int64
}

var (
	fx      *fixture
	fxUnico sync.Once
)

func preparaFixture(t *testing.T) *fixture {
	t.Helper()
	fxUnico.Do(func() { fx = creaFixture(t) })
	if fx == nil {
		t.Fatal("preparazione dei dati di prova fallita (vedi il primo errore)")
	}
	return fx
}

func creaFixture(t *testing.T) *fixture {
	url := strings.TrimRight(valore("TEST_API_URL", "http://localhost:8080"), "/")
	ctx := context.Background()
	collega := func(variabile, cosa string) *pgxpool.Pool {
		connessione := os.Getenv(variabile)
		if connessione == "" {
			t.Fatalf("imposta %s con lo stesso database del backend (%s)", variabile, cosa)
		}
		db, err := pgxpool.New(ctx, connessione)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	db := collega("TEST_DATABASE_URL", "database globale, DATABASE_URL")
	sped := collega("TEST_DATABASE_SPEDIZIONI_URL", "database delle spedizioni, DATABASE_SPEDIZIONI_URL")

	b := make([]byte, 4)
	rand.Read(b)
	f := &fixture{url: url, db: db, sped: sped, suffisso: hex.EncodeToString(b)}

	inserisci := func(sql string, args ...any) int64 {
		var id int64
		if err := db.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("dati di prova: %v", err)
		}
		return id
	}
	contatore := 0
	utente := func(nome string) int64 {
		contatore++
		telefono := fmt.Sprintf("8%s%d", f.suffisso[:6], contatore)
		telefono = strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'f' {
				return '0' + (r - 'a')
			}
			return r
		}, telefono)
		return inserisci(`INSERT INTO utenti (nome, cognome, prefisso, nr_telefono, email, pwd_hash)
			VALUES ($1, 'Test', '+39', $2, $3, '!') RETURNING id`, nome, telefono, nome+"."+f.suffisso+"@test.it")
	}

	// due città, ognuna con la sua sede (database globale) e le sue impostazioni
	// predefinite (database delle spedizioni)
	f.nazione = "Nazione " + strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return 'g' + (r - '0')
		}
		return r
	}, f.suffisso)
	nazione := inserisci(`INSERT INTO nazioni (nome) VALUES ($1) RETURNING id`, f.nazione)
	regione := inserisci(`INSERT INTO regioni (nome, id_nazione) VALUES ('Regione', $1) RETURNING id`, nazione)
	citta := inserisci(`INSERT INTO citta (nome, id_regione) VALUES ('Trento', $1) RETURNING id`, regione)
	cittaAltra := inserisci(`INSERT INTO citta (nome, id_regione) VALUES ('Bolzano', $1) RETURNING id`, regione)
	indirizzo := func(via, civico, cap string, idCitta int64) int64 {
		return inserisci(`INSERT INTO indirizzi (via, civico, cod_postale, id_citta) VALUES ($1, $2, $3, $4) RETURNING id`,
			via, civico, cap, idCitta)
	}
	sede := func(nome string, idCitta, idIndirizzo int64) int64 {
		id := inserisci(`INSERT INTO sedi (nome, id_citta, id_indirizzo) VALUES ($1, $2, $3) RETURNING id`,
			nome+" "+f.suffisso, idCitta, idIndirizzo)
		if _, err := sped.Exec(ctx, `INSERT INTO impostazioni (id_sede) VALUES ($1)`, id); err != nil {
			t.Fatalf("dati di prova: %v", err)
		}
		return id
	}
	// l'indirizzo della sede sta nel database globale; quelli di ritiro e consegna nel
	// database delle spedizioni (del gruppo della sede: qui il gruppo 0)
	f.idSede = sede("Sede Trento", citta, indirizzo("Via Brennero", "1", "38121", citta))
	f.idSedeAltra = sede("Sede Bolzano", cittaAltra, indirizzo("Via Galvani", "2", "39100", cittaAltra))
	indirizzoSpedizioni := func(via, civico, cap string, idSede, idCitta int64) int64 {
		var id int64
		if err := sped.QueryRow(ctx, `
			INSERT INTO indirizzi (id_sede, id_citta, via, civico, cod_postale) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			idSede, idCitta, via, civico, cap).Scan(&id); err != nil {
			t.Fatalf("dati di prova: %v", err)
		}
		return id
	}
	f.idRitiro = indirizzoSpedizioni("Via Roma", "1", "38121", f.idSede, citta)
	f.idConsegna = indirizzoSpedizioni("Via Museo", "12", "38121", f.idSede, citta)
	f.idAltro = indirizzoSpedizioni("Via Belenzani", "3", "38121", f.idSede, citta)
	f.idIndirizzoAltro = indirizzoSpedizioni("Via Museo", "30", "39100", f.idSedeAltra, cittaAltra)

	ruolo := func(tabella, nome string, idSede int64) int64 {
		return inserisci(`INSERT INTO `+tabella+` (id_utente, id_sede) VALUES ($1, $2) RETURNING id`, utente(nome), idSede)
	}
	f.idOperatore = ruolo("operatori_logistici", "operatore", f.idSede)
	f.idCorriere1 = ruolo("corrieri", "corriere1", f.idSede)
	f.idCorriere2 = ruolo("corrieri", "corriere2", f.idSede)
	f.idCorrierePos = ruolo("corrieri", "corrierepos", f.idSede)
	f.idCorriereFermo = ruolo("corrieri", "corrierefermo", f.idSede)
	f.idOperatoreAltro = ruolo("operatori_logistici", "operatorealtro", f.idSedeAltra)
	f.idCorriereAltro = ruolo("corrieri", "corrierealtro", f.idSedeAltra)
	f.idMittente = inserisci(`INSERT INTO clienti (id_utente) VALUES ($1) RETURNING id`, utente("mittente"))
	f.idDestinatario = inserisci(`INSERT INTO clienti (id_utente) VALUES ($1) RETURNING id`, utente("destinatario"))
	f.idAmministratore = inserisci(`INSERT INTO amministratori (id_utente) VALUES ($1) RETURNING id`, utente("amministratore"))
	return f
}

func valore(nome, predefinito string) string {
	if v := strings.TrimSpace(os.Getenv(nome)); v != "" {
		return v
	}
	return predefinito
}

type risposta struct {
	stato  int
	header http.Header
	corpo  map[string]any
	grezzo []byte
}

func (f *fixture) chiama(t *testing.T, metodo, percorso string, corpo any, header map[string]string) risposta {
	t.Helper()
	var dati []byte
	switch c := corpo.(type) {
	case nil:
	case string:
		dati = []byte(c)
	default:
		dati, _ = json.Marshal(c)
	}
	req, err := http.NewRequest(metodo, f.url+percorso, bytes.NewReader(dati))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("chiamata al server fallita: %v. Controlla che il backend sia avviato", err)
	}
	defer res.Body.Close()
	grezzo, _ := io.ReadAll(res.Body)
	var j map[string]any
	json.Unmarshal(grezzo, &j)
	return risposta{stato: res.StatusCode, header: res.Header, corpo: j, grezzo: grezzo}
}

func comeOperatore(f *fixture) map[string]string {
	return map[string]string{"X-Id-Operatore": strconv.Itoa(int(f.idOperatore))}
}

func comeAmministratore(f *fixture) map[string]string {
	return map[string]string{"X-Id-Amministratore": strconv.Itoa(int(f.idAmministratore))}
}

func comeOperatoreAltro(f *fixture) map[string]string {
	return map[string]string{"X-Id-Operatore": strconv.Itoa(int(f.idOperatoreAltro))}
}

func (f *fixture) elenco(t *testing.T, chi map[string]string, query string, atteso int) (map[int]map[string]any, risposta) {
	t.Helper()
	r := f.chiama(t, http.MethodGet, "/api/spedizioni?"+query, nil, chi)
	if r.stato != atteso {
		t.Fatalf("GET /api/spedizioni?%s: atteso %d, ottenuto %d: %s", query, atteso, r.stato, r.grezzo)
	}
	voci := map[int]map[string]any{}
	if dati, ok := r.corpo["dati"].([]any); ok {
		for _, d := range dati {
			v := d.(map[string]any)
			voci[int(v["id"].(float64))] = v
		}
	}
	return voci, r
}

func comeCorriere(id int64) map[string]string {
	return map[string]string{"X-Id-Corriere": strconv.Itoa(int(id))}
}

func (f *fixture) corpoValido(codice string) map[string]any {
	return map[string]any{
		"cod_ordine":                   codice + "-" + f.suffisso,
		"id_cliente_mittente":          f.idMittente,
		"id_cliente_destinatario":      f.idDestinatario,
		"dataora_richiesta_spedizione": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339),
		"id_indirizzo_ritiro":          f.idRitiro,
		"id_indirizzo_spedizione":      f.idConsegna,
	}
}

func (f *fixture) nuovaSpedizione(t *testing.T, codice string) int {
	t.Helper()
	r := f.chiama(t, http.MethodPost, "/api/spedizioni", f.corpoValido(codice), comeOperatore(f))
	if r.stato != http.StatusCreated {
		t.Fatalf("creazione: atteso 201, ottenuto %d: %s", r.stato, r.grezzo)
	}
	return int(r.corpo["id"].(float64))
}

func (f *fixture) invia(t *testing.T, metodo string, id int, sotto string, chi map[string]string, corpo map[string]any, atteso int) risposta {
	t.Helper()
	r := f.chiama(t, metodo, "/api/spedizioni/"+strconv.Itoa(id)+sotto, corpo, chi)
	if r.stato != atteso {
		t.Fatalf("%s %s %v: atteso %d, ottenuto %d: %s", metodo, sotto, corpo, atteso, r.stato, r.grezzo)
	}
	return r
}

func (f *fixture) stato(t *testing.T, id int, chi map[string]string, corpo map[string]any, atteso int) risposta {
	t.Helper()
	return f.invia(t, http.MethodPatch, id, "/stato", chi, corpo, atteso)
}

func (f *fixture) assegna(t *testing.T, id int, idCorriere int64, atteso int) risposta {
	t.Helper()
	return f.invia(t, http.MethodPost, id, "/assegnazioni", comeOperatore(f), map[string]any{"id_corriere": idCorriere}, atteso)
}

func (f *fixture) tentativo(t *testing.T, id int, chi map[string]string, corpo map[string]any, atteso int) risposta {
	t.Helper()
	return f.invia(t, http.MethodPost, id, "/tentativi", chi, corpo, atteso)
}

func (f *fixture) storico(t *testing.T, id int) int {
	t.Helper()
	return f.conta(t, `SELECT count(*) FROM cambiamenti_spedizioni WHERE id_spedizione = $1`, id)
}

func campiInErrore(r risposta) []string {
	var campi []string
	dettagli, _ := r.corpo["dettagli"].([]any)
	for _, d := range dettagli {
		campi = append(campi, d.(map[string]any)["campo"].(string))
	}
	return campi
}

func contiene(lista []string, x string) bool {
	for _, v := range lista {
		if v == x {
			return true
		}
	}
	return false
}

// tabelleSpedizioni sono nel database delle spedizioni; tutte le altre in quello globale.
// Le chiavi di idempotenza controllate nei test sono quelle delle spedizioni.
var tabelleSpedizioni = regexp.MustCompile(`\b(spedizioni|assegnazioni|note|tentativi|cambiamenti_spedizioni|impostazioni|motivi|ultime_posizioni_corrieri|chiavi_idempotenza)\b`)

// conta esegue un count(*) nel database che contiene le tabelle della query.
func (f *fixture) conta(t *testing.T, sql string, args ...any) int {
	t.Helper()
	db := f.db
	if tabelleSpedizioni.MatchString(sql) {
		db = f.sped
	}
	var n int
	if err := db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// POST /api/spedizioni: l'operatore crea una spedizione valida, che nasce "creata" e senza corriere.
func TestCreaSpedizione(t *testing.T) {
	f := preparaFixture(t)

	r := f.chiama(t, http.MethodPost, "/api/spedizioni", f.corpoValido("OK"), comeOperatore(f))
	if r.stato != http.StatusCreated {
		t.Fatalf("atteso 201, ottenuto %d: %s", r.stato, r.grezzo)
	}
	if tipo, _, _ := mime.ParseMediaType(r.header.Get("Content-Type")); tipo != "application/json" {
		t.Fatalf("Content-Type inatteso: %q", r.header.Get("Content-Type"))
	}
	if r.corpo["stato"] != "creata" || r.corpo["id_corriere"] != nil || r.corpo["id"].(float64) <= 0 ||
		r.corpo["is_reso"] != false || r.corpo["ritirata_il"] != nil {
		t.Fatalf("spedizione creata non corretta: %s", r.grezzo)
	}
}

// PATCH /api/spedizioni/{id}/stato: il corriere porta una spedizione assegnata fino a
// "consegnata" e ogni passaggio finisce nello storico con il suo autore.
func TestCambioStato(t *testing.T) {
	f := preparaFixture(t)
	c1 := comeCorriere(f.idCorriere1)

	id := f.nuovaSpedizione(t, "CICLO")
	f.assegna(t, id, f.idCorriere1, 201)
	f.stato(t, id, c1, map[string]any{"stato": "ritirata"}, 200)
	f.stato(t, id, c1, map[string]any{"stato": "in consegna"}, 200)
	r := f.stato(t, id, c1, map[string]any{"stato": "consegnata"}, 200)
	if r.corpo["stato"] != "consegnata" || r.corpo["is_reso"] != false {
		t.Fatalf("stato finale errato: %s", r.grezzo)
	}
	if n := f.storico(t, id); n != 5 {
		t.Fatalf("attese 5 righe di storico, trovate %d", n)
	}
	if n := f.conta(t, `SELECT count(*) FROM cambiamenti_spedizioni WHERE id_spedizione = $1 AND id_corriere = $2`, id, f.idCorriere1); n != 3 {
		t.Fatalf("attese 3 righe di storico del corriere, trovate %d", n)
	}
}

// Caso negativo: cambio di stato di una spedizione che non esiste, 404.
func TestCambioStatoSpedizioneInesistente(t *testing.T) {
	f := preparaFixture(t)
	f.stato(t, 999999999, comeCorriere(f.idCorriere1), map[string]any{"stato": "ritirata"}, 404)
}
