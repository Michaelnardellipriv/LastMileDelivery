//go:build integration

package integration

import (
	"context"
	"net/http"
	"strconv"
	"testing"
)

// Test trasversali: non riguardano un endpoint solo ma regole che valgono per tutti
// (Idempotency-Key salvata nel database, Row-Level Security per sede).

func TestIdempotenzaNelDatabase(t *testing.T) {
	f := preparaFixture(t)
	corpo := f.corpoValido("IDEM-DB")
	chi := comeOperatore(f)
	chi["Idempotency-Key"] = "idem-db-" + f.suffisso

	prima := f.chiama(t, http.MethodPost, "/api/spedizioni", corpo, chi)
	seconda := f.chiama(t, http.MethodPost, "/api/spedizioni", corpo, chi)
	if prima.stato != http.StatusCreated || seconda.stato != http.StatusCreated || seconda.header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("la seconda richiesta restituisce la prima risposta: %d %d %v", prima.stato, seconda.stato, seconda.header)
	}
	if prima.corpo["id"] != seconda.corpo["id"] {
		t.Fatalf("stessa spedizione nelle due risposte: %v %v", prima.corpo["id"], seconda.corpo["id"])
	}
	if n := f.conta(t, `SELECT count(*) FROM spedizioni WHERE cod_ordine = $1`, corpo["cod_ordine"]); n != 1 {
		t.Fatalf("una sola spedizione creata, trovate %d", n)
	}
	// la chiave sta nel database: vale per tutte le repliche e dopo un riavvio
	if n := f.conta(t, `SELECT count(*) FROM chiavi_idempotenza WHERE chiave LIKE '%' || $1 AND stato_http = 201`, chi["Idempotency-Key"]); n != 1 {
		t.Fatalf("risposta salvata nella tabella chiavi_idempotenza: %d", n)
	}
	diverso := f.corpoValido("IDEM-DB-ALTRO")
	if r := f.chiama(t, http.MethodPost, "/api/spedizioni", diverso, chi); r.stato != http.StatusConflict {
		t.Fatalf("stessa chiave con dati diversi: atteso 409, ottenuto %d", r.stato)
	}
}

// La Row-Level Security è la rete di sicurezza: anche una query senza filtro per sede,
// eseguita da un utente normale, vede solo le righe della sede dichiarata.
func TestRowLevelSecurity(t *testing.T) {
	f := preparaFixture(t)
	id := f.nuovaSpedizione(t, "RLS")
	ctx := context.Background()
	tx, err := f.sped.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) // annulla anche il ruolo di prova

	ruolo := "rls_prova_" + f.suffisso
	for _, sql := range []string{
		`CREATE ROLE ` + ruolo + ` NOLOGIN NOSUPERUSER NOBYPASSRLS`,
		`GRANT SELECT ON spedizioni, note, cambiamenti_spedizioni TO ` + ruolo,
		`SET LOCAL ROLE ` + ruolo,
	} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	visibili := func(tutte, sede string) int {
		t.Helper()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tutte_le_sedi', $1, true), set_config('app.id_sede', $2, true)`, tutte, sede); err != nil {
			t.Fatal(err)
		}
		var n int
		// nessun filtro per sede nella query: filtra il database
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM spedizioni WHERE id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := visibili("", strconv.FormatInt(f.idSede, 10)); n != 1 {
		t.Errorf("la sede di Trento vede la sua spedizione: %d", n)
	}
	if n := visibili("", strconv.FormatInt(f.idSedeAltra, 10)); n != 0 {
		t.Errorf("la sede di Bolzano non vede la spedizione di Trento: %d", n)
	}
	if n := visibili("si", ""); n != 1 {
		t.Errorf("l'amministratore vede tutte le sedi: %d", n)
	}
	if n := visibili("", ""); n != 0 {
		t.Errorf("senza sede dichiarata non si vede nulla: %d", n)
	}
}

const (
	percorsoMotiviAdmin = "/api/impostazioni/motivi"
	percorsoUtenti      = "/api/utenti"
)

// percorsoImpostazioni: ogni sede ha le sue impostazioni.
func percorsoImpostazioni(idSede int64) string {
	return "/api/sedi/" + strconv.FormatInt(idSede, 10) + "/impostazioni"
}
