//go:build integration

package integration

import (
	"net/http"
	"testing"
)

func (f *fixture) dettaglio(t *testing.T, id int, chi map[string]string, atteso int) risposta {
	t.Helper()
	return f.invia(t, http.MethodGet, id, "", chi, nil, atteso)
}

func (f *fixture) nota(t *testing.T, id int, chi map[string]string, corpo map[string]any, atteso int) risposta {
	t.Helper()
	return f.invia(t, http.MethodPost, id, "/note", chi, corpo, atteso)
}

func autoreNota(n map[string]any) (string, int64) {
	a, ok := n["autore"].(map[string]any)
	if !ok {
		return "", 0
	}
	return a["ruolo"].(string), int64(a["id"].(float64))
}

// GET /api/spedizioni/{id}: operatore e amministratore vedono la spedizione con corriere,
// tentativi, indirizzi e note, con autore e motivo.
func TestDettaglioSpedizione(t *testing.T) {
	f := preparaFixture(t)
	op, c1, admin := comeOperatore(f), comeCorriere(f.idCorriere1), comeAmministratore(f)

	id := f.nuovaSpedizione(t, "DETT")
	f.assegna(t, id, f.idCorriere1, 201)
	f.tentativo(t, id, c1, map[string]any{"tipo": "ritiro", "nota": "mittente assente", "motivo": "mittente assente"}, 201)
	f.stato(t, id, c1, map[string]any{"stato": "ritirata"}, 200)
	f.nota(t, id, op, map[string]any{"nota": "in arrivo"}, 201)

	for _, chi := range []map[string]string{op, admin} {
		r := f.dettaglio(t, id, chi, 200)
		c := r.corpo
		if int(c["id"].(float64)) != id || c["stato"] != "ritirata" || c["cod_ordine"] != "DETT-"+f.suffisso {
			t.Errorf("dati della spedizione: %s", r.grezzo)
		}
		if int64(c["id_corriere"].(float64)) != f.idCorriere1 || int(c["tentativi_ritiro_falliti"].(float64)) != 1 ||
			int(c["tentativi_consegna_falliti"].(float64)) != 0 || c["annullata_il"] != nil || c["conclusa_il"] != nil {
			t.Errorf("corriere, tentativi e date: %s", r.grezzo)
		}
		if _, ok := c["indirizzo_ritiro"].(map[string]any)["via"]; !ok {
			t.Errorf("indirizzo di ritiro: %s", r.grezzo)
		}
		note := c["note"].([]any)
		if len(note) != 2 {
			t.Fatalf("attese 2 note (tentativo e nota libera): %s", r.grezzo)
		}
		if ruolo, _ := autoreNota(note[0].(map[string]any)); ruolo != "corriere" || note[0].(map[string]any)["motivo"] != "mittente assente" {
			t.Errorf("nota del tentativo con autore e motivo: %v", note[0])
		}
	}
}
