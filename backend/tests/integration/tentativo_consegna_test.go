//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// corriereVisibile: il corriere compare tra le posizioni che l'operatore vede
// (GET /api/corrieri/posizioni mostra solo i corrieri con spedizioni in consegna).
func (f *fixture) corriereVisibile(t *testing.T, idCorriere int64) bool {
	t.Helper()
	r := f.chiama(t, http.MethodGet, "/api/corrieri/posizioni", nil, comeOperatore(f))
	if r.stato != http.StatusOK {
		t.Fatalf("GET /api/corrieri/posizioni: atteso 200, ottenuto %d: %s", r.stato, r.grezzo)
	}
	corrieri, _ := r.corpo["corrieri"].([]any)
	for _, c := range corrieri {
		if int64(c.(map[string]any)["id_corriere"].(float64)) == idCorriere {
			return true
		}
	}
	return false
}

// UC8, happy path: il corriere in consegna registra un tentativo fallito, l'operatore
// riporta la spedizione in "ritirata" e il corriere smette di comparire tra le posizioni.
// Lo storico e il tentativo finiscono nel database.
func TestTentativoConsegnaERientro(t *testing.T) {
	f := preparaFixture(t)
	c := comeCorriere(f.idCorrierePos)

	id := f.nuovaSpedizione(t, "UC8")
	f.assegna(t, id, f.idCorrierePos, 201)
	f.stato(t, id, c, map[string]any{"stato": "ritirata"}, 200)
	f.stato(t, id, c, map[string]any{"stato": "in consegna"}, 200)

	if r := f.chiama(t, http.MethodPost, "/api/corrieri/posizione",
		map[string]any{"latitudine": 46.07, "longitudine": 11.12}, c); r.stato != http.StatusCreated {
		t.Fatalf("invio della posizione: atteso 201, ottenuto %d: %s", r.stato, r.grezzo)
	}
	if !f.corriereVisibile(t, f.idCorrierePos) {
		t.Fatal("con una spedizione in consegna l'operatore deve vedere la posizione del corriere")
	}

	r := f.tentativo(t, id, c, map[string]any{"tipo": "consegna", "motivo": "destinatario assente", "nota": "citofono senza risposta"}, 201)
	if r.corpo["stato"] != "in consegna" {
		t.Fatalf("dopo il primo tentativo la spedizione resta in consegna: %s", r.grezzo)
	}
	r = f.stato(t, id, comeOperatore(f), map[string]any{"stato": "ritirata"}, 200)
	if r.corpo["stato"] != "ritirata" {
		t.Fatalf("l'operatore riporta la spedizione in ritirata: %s", r.grezzo)
	}

	if f.corriereVisibile(t, f.idCorrierePos) {
		t.Fatal("senza spedizioni in consegna la posizione del corriere non deve più essere visibile")
	}
	if n := f.conta(t, `SELECT count(*) FROM tentativi WHERE id_spedizione = $1`, id); n != 1 {
		t.Fatalf("atteso 1 tentativo nel database, trovati %d", n)
	}
}

// UC8, caso negativo: tentativo di consegna su una spedizione che non esiste, 404.
func TestTentativoSpedizioneInesistente(t *testing.T) {
	f := preparaFixture(t)
	f.tentativo(t, 999999999, comeCorriere(f.idCorrierePos),
		map[string]any{"tipo": "consegna", "motivo": "destinatario assente", "nota": "citofono senza risposta"}, 404)
}

// Regressione (bug-report-01.md): dopo il rientro in ritirata il corriere ha smesso di
// condividere la posizione. Quando rimette la spedizione in consegna, l'operatore non deve
// vedere come attuale la posizione dell'uscita precedente, finché il corriere non ne
// manda una nuova.
func TestPosizioneDellUscitaPrecedenteNonVisibile(t *testing.T) {
	f := preparaFixture(t)
	c := comeCorriere(f.idCorriereFermo)

	id := f.nuovaSpedizione(t, "BUG01")
	f.assegna(t, id, f.idCorriereFermo, 201)
	f.stato(t, id, c, map[string]any{"stato": "ritirata"}, 200)
	f.stato(t, id, c, map[string]any{"stato": "in consegna"}, 200)
	if r := f.chiama(t, http.MethodPost, "/api/corrieri/posizione",
		map[string]any{"latitudine": 46.07, "longitudine": 11.12}, c); r.stato != http.StatusCreated {
		t.Fatalf("invio della posizione: atteso 201, ottenuto %d: %s", r.stato, r.grezzo)
	}
	f.tentativo(t, id, c, map[string]any{"tipo": "consegna", "motivo": "destinatario assente", "nota": "citofono senza risposta"}, 201)
	f.stato(t, id, comeOperatore(f), map[string]any{"stato": "ritirata"}, 200)

	// nuova uscita, senza nuove posizioni
	f.stato(t, id, c, map[string]any{"stato": "in consegna"}, 200)
	if f.corriereVisibile(t, f.idCorriereFermo) {
		t.Fatal("l'operatore vede come attuale la posizione inviata nell'uscita precedente")
	}
}
