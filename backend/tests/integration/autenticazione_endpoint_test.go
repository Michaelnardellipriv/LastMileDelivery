//go:build integration

package integration

import (
	"net/http"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func (f *fixture) emailDi(nome string) string {
	return nome + "." + f.suffisso + "@test.it"
}

func (f *fixture) impostaPassword(t *testing.T, email, password string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(t.Context(), `UPDATE utenti SET pwd_hash = $2 WHERE email = $1`, email, string(hash)); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) login(t *testing.T, corpo map[string]any, atteso int) risposta {
	t.Helper()
	r := f.chiama(t, http.MethodPost, "/api/auth/login", corpo, nil)
	if r.stato != atteso {
		t.Fatalf("login %v: atteso %d, ottenuto %d: %s", corpo["email"], atteso, r.stato, r.grezzo)
	}
	return r
}

func conToken(r risposta) map[string]string {
	return map[string]string{"Authorization": "Bearer " + r.corpo["token"].(string)}
}

// POST /api/auth/login: l'operatore entra con email e password e usa il token ricevuto.
func TestLogin(t *testing.T) {
	f := preparaFixture(t)
	f.impostaPassword(t, f.emailDi("operatore"), "PasswordOperatore1")

	r := f.login(t, map[string]any{"email": f.emailDi("operatore"), "password": "PasswordOperatore1"}, 200)
	utente := r.corpo["utente"].(map[string]any)
	if r.corpo["tipo"] != "Bearer" || r.corpo["scade_il"] == nil || utente["ruolo"] != "operatore" ||
		int64(utente["id"].(float64)) != f.idOperatore || utente["email"] != f.emailDi("operatore") {
		t.Fatalf("risposta del login: %s", r.grezzo)
	}
	if r.header.Get("Cache-Control") != "no-store" {
		t.Errorf("il token non va messo in cache: %q", r.header.Get("Cache-Control"))
	}
	if e := f.chiama(t, http.MethodGet, "/api/spedizioni", nil, conToken(r)); e.stato != 200 {
		t.Fatalf("elenco con il token dell'operatore: %d %s", e.stato, e.grezzo)
	}
}
