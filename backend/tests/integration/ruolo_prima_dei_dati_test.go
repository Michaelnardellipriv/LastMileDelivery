//go:build integration

package integration

import (
	"net/http"
	"strconv"
	"testing"
)

// Il ruolo si controlla prima dei dati: chi non può fare l'operazione riceve 403 anche con
// un corpo vuoto o sbagliato, non un 400 con le regole dei campi (security-review.md, C1).
func TestRuoloControllatoPrimaDeiDati(t *testing.T) {
	f := preparaFixture(t)
	id := f.nuovaSpedizione(t, "RUOLO")
	cliente := map[string]string{"X-Id-Cliente": strconv.Itoa(int(f.idMittente))}
	corriere := comeCorriere(f.idCorrierePos)

	casi := []struct {
		nome     string
		metodo   string
		percorso string
		corpo    any
		chi      map[string]string
	}{
		{"corriere crea una spedizione, corpo vuoto", http.MethodPost, "/api/spedizioni", map[string]any{}, corriere},
		{"cliente crea una spedizione, campo sconosciuto", http.MethodPost, "/api/spedizioni", map[string]any{"x": 1}, cliente},
		{"amministratore crea una spedizione, corpo vuoto", http.MethodPost, "/api/spedizioni", map[string]any{}, comeAmministratore(f)},
		{"operatore registra un tentativo, corpo vuoto", http.MethodPost, "/api/spedizioni/" + strconv.Itoa(id) + "/tentativi", map[string]any{}, comeOperatore(f)},
		{"cliente cambia lo stato, corpo vuoto", http.MethodPatch, "/api/spedizioni/" + strconv.Itoa(id) + "/stato", map[string]any{}, cliente},
	}
	for _, c := range casi {
		r := f.chiama(t, c.metodo, c.percorso, c.corpo, c.chi)
		if r.stato != http.StatusForbidden {
			t.Errorf("%s: stato %d, atteso 403", c.nome, r.stato)
		}
	}

	// chi ha il ruolo giusto riceve ancora 400 con i campi da correggere
	if r := f.chiama(t, http.MethodPost, "/api/spedizioni", map[string]any{}, comeOperatore(f)); r.stato != http.StatusBadRequest {
		t.Errorf("operatore, corpo vuoto: stato %d, atteso 400", r.stato)
	}
	if r := f.chiama(t, http.MethodPost, "/api/spedizioni/"+strconv.Itoa(id)+"/tentativi", map[string]any{}, corriere); r.stato != http.StatusBadRequest {
		t.Errorf("corriere, tentativo senza tipo: stato %d, atteso 400", r.stato)
	}
}

// Anche un campo sconosciuto nel corpo ({"x":1}) non deve passare prima del ruolo: chi non
// può fare l'operazione riceve 403, non 400 "campo non previsto: x".
func TestCampoSconosciutoDaRuoloSbagliato(t *testing.T) {
	f := preparaFixture(t)
	sped := "/api/spedizioni/" + strconv.Itoa(f.nuovaSpedizione(t, "CAMPO"))
	sede := "/api/sedi/" + strconv.Itoa(int(f.idSede))
	cliente := map[string]string{"X-Id-Cliente": strconv.Itoa(int(f.idMittente))}
	corriere := comeCorriere(f.idCorrierePos)
	corpo := map[string]any{"x": 1}

	casi := []struct {
		chi      string
		metodo   string
		percorso string
		header   map[string]string
	}{
		{"corriere", http.MethodPost, "/api/clienti", corriere},
		{"operatore", http.MethodPost, "/api/utenti", comeOperatore(f)},
		{"corriere", http.MethodPatch, "/api/utenti/1", corriere},
		{"operatore", http.MethodPost, "/api/sedi", comeOperatore(f)},
		{"corriere", http.MethodPatch, sede, corriere},
		{"operatore", http.MethodPatch, sede + "/impostazioni", comeOperatore(f)},
		{"operatore", http.MethodPost, "/api/impostazioni/motivi", comeOperatore(f)},
		{"corriere", http.MethodPatch, "/api/impostazioni/motivi/1", corriere},
		{"operatore", http.MethodPost, "/api/corrieri/posizione", comeOperatore(f)},
		{"corriere", http.MethodPost, "/api/indirizzi", corriere},
		{"corriere", http.MethodPatch, sped, corriere},
		{"cliente", http.MethodPost, sped + "/assegnazioni", cliente},
		{"cliente", http.MethodPost, sped + "/note", cliente},
		{"cliente", http.MethodPost, "/api/spedizioni", cliente},
		{"operatore", http.MethodPost, sped + "/tentativi", comeOperatore(f)},
		{"cliente", http.MethodPatch, sped + "/stato", cliente},
	}
	for _, c := range casi {
		r := f.chiama(t, c.metodo, c.percorso, corpo, c.header)
		if r.stato != http.StatusForbidden {
			t.Errorf("%s %s da %s con un campo sconosciuto: stato %d %s, atteso 403", c.metodo, c.percorso, c.chi, r.stato, r.grezzo)
		}
	}

	// con il ruolo giusto il campo sconosciuto resta un 400
	if r := f.chiama(t, http.MethodPatch, sped, corpo, comeOperatore(f)); r.stato != http.StatusBadRequest {
		t.Errorf("operatore con un campo sconosciuto: stato %d, atteso 400", r.stato)
	}
}
