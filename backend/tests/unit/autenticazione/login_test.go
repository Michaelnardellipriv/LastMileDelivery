package autenticazione_test

import (
	"lastmiledelivery/backend/internal/autenticazione"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"lastmiledelivery/backend/internal/errori"
	"lastmiledelivery/backend/internal/identita"
)

// sessioniFinte: le sessioni del login, come nella tabella sessioni del database.
type sessioniFinte struct {
	aperte map[string]bool
	nuove  int
	fine   time.Time // fine delle sessioni (zero: nessun limite)
}

func (s *sessioniFinte) Apri(_ context.Context, _ int64, _ identita.Richiedente, _ string) (string, error) {
	s.nuove++
	id := "sessione-" + string(rune('0'+s.nuove))
	s.aperte[id] = true
	return id, nil
}

func (s *sessioniFinte) Valida(_ context.Context, r identita.Richiedente) (time.Time, error) {
	if !s.aperte[r.Sessione] {
		return time.Time{}, &errori.NonAutenticato{Messaggio: "sessione chiusa o scaduta: rifare il login"}
	}
	return s.fine, nil
}

func (s *sessioniFinte) Chiudi(_ context.Context, id, _ string) error {
	s.aperte[id] = false
	return nil
}

type archivioFinto struct {
	tranne      string         // sessione lasciata aperta dall'ultimo cambio di password
	destinatari map[int64]bool // clienti con almeno una spedizione in arrivo
	account     map[string]autenticazione.Account
	recuperi    map[string]int64
	recenti     int
	nuovoHash   string
}

func (a *archivioFinto) PerEmail(_ context.Context, email string) (autenticazione.Account, bool, error) {
	acc, ok := a.account[strings.ToLower(email)]
	return acc, ok, nil
}

func (a *archivioFinto) DestinatarioDiSpedizioni(_ context.Context, idCliente int64) (bool, error) {
	return a.destinatari[idCliente], nil
}

func (a *archivioFinto) PerRuolo(_ context.Context, r identita.Richiedente) (autenticazione.Account, error) {
	for _, acc := range a.account {
		for _, ruolo := range acc.Ruoli {
			if ruolo.Ruolo == r.Ruolo && ruolo.ID == r.ID {
				return acc, nil
			}
		}
	}
	return autenticazione.Account{}, &errori.NonAutenticato{Messaggio: "utente non riconosciuto"}
}

func (a *archivioFinto) AggiornaPassword(_ context.Context, idUtente int64, hash, tranne string) error {
	a.tranne = tranne
	for email, acc := range a.account {
		if acc.IDUtente == idUtente {
			acc.PwdHash = hash
			a.account[email] = acc
		}
	}
	return nil
}

func (a *archivioFinto) RecuperiRecenti(context.Context, int64, time.Time) (int, error) {
	return a.recenti, nil
}

func (a *archivioFinto) CreaRecupero(_ context.Context, idUtente int64, tokenHash string, _ time.Time) error {
	a.recuperi[tokenHash] = idUtente
	return nil
}

func (a *archivioFinto) UsaRecupero(_ context.Context, tokenHash, nuovoHash string) (bool, error) {
	if _, ok := a.recuperi[tokenHash]; !ok {
		return false, nil
	}
	delete(a.recuperi, tokenHash)
	a.nuovoHash = nuovoHash
	return true, nil
}

type servizioEmailFinto struct {
	destinatario, testo string
}

func (p *servizioEmailFinto) Invia(_ context.Context, destinatario, _, testo string) error {
	p.destinatario, p.testo = destinatario, testo
	return nil
}

func p[T any](v T) *T { return &v }

func tipoErrore(err error) string {
	var validazione *errori.Validazione
	var nonAutenticato *errori.NonAutenticato
	var nonAutorizzato *errori.NonAutorizzato
	var conflitto *errori.Conflitto
	switch {
	case err == nil:
		return "nessuno"
	case errors.As(err, &validazione):
		return "400"
	case errors.As(err, &nonAutenticato):
		return "401"
	case errors.As(err, &nonAutorizzato):
		return "403"
	case errors.As(err, &conflitto):
		return "409"
	}
	return err.Error()
}

var (
	operatore = identita.Richiedente{Ruolo: identita.Operatore, ID: 1}
	cliente   = identita.Richiedente{Ruolo: identita.Cliente, ID: 7}
)

var sessioniDiProva *sessioniFinte

// servizioDiProva: un operatore e un cliente destinatario, tutti e due con la password
// Password123.
func servizioDiProva(t *testing.T) *autenticazione.Servizio {
	t.Helper()
	hash, err := autenticazione.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	a := &archivioFinto{
		account: map[string]autenticazione.Account{
			"operatore@test.it":    {IDUtente: 10, Nome: "Oscar", Email: "operatore@test.it", PwdHash: hash, Attivo: true, Ruoli: []identita.Richiedente{operatore}},
			"destinatario@test.it": {IDUtente: 11, Nome: "Dora", Email: "destinatario@test.it", PwdHash: hash, Attivo: true, Ruoli: []identita.Richiedente{cliente}},
		},
		destinatari: map[int64]bool{cliente.ID: true},
		recuperi:    map[string]int64{},
	}
	sessioniDiProva = &sessioniFinte{aperte: map[string]bool{}}
	return autenticazione.NuovoServizio(a, sessioniDiProva, firmatario, &servizioEmailFinto{}, "https://app.test/reimposta")
}

// ===== POST /api/auth/login =====

// Happy path: l'operatore entra e il token lo identifica, legato a una sessione aperta.
func TestLoginOperatore(t *testing.T) {
	s := servizioDiProva(t)
	sess, err := s.Login(context.Background(), p("operatore@test.it"), p("Password123"), nil)
	if err != nil || sess.Token == "" || sess.Ruolo.Ruolo != operatore.Ruolo || sess.Ruolo.ID != operatore.ID {
		t.Fatalf("login dell'operatore: %+v %v", sess, err)
	}
	r, err := firmatario.Verifica(sess.Token)
	if err != nil || r.Ruolo != operatore.Ruolo || r.ID != operatore.ID || !sessioniDiProva.aperte[r.Sessione] {
		t.Fatalf("il token identifica l'operatore e la sua sessione aperta: %+v %v", r, err)
	}
}

// Happy path: il cliente destinatario entra come cliente; l'email non distingue le maiuscole.
func TestLoginClienteDestinatario(t *testing.T) {
	sess, err := servizioDiProva(t).Login(context.Background(), p("Destinatario@Test.it"), p("Password123"), nil)
	if err != nil || sess.Token == "" || sess.Ruolo.Ruolo != cliente.Ruolo || sess.Ruolo.ID != cliente.ID {
		t.Fatalf("login del cliente destinatario: %+v %v", sess, err)
	}
}

// Caso negativo: password sbagliata, 401.
func TestLoginPasswordSbagliata(t *testing.T) {
	if _, err := servizioDiProva(t).Login(context.Background(), p("operatore@test.it"), p("Sbagliata1"), nil); tipoErrore(err) != "401" {
		t.Fatalf("password sbagliata: atteso 401, ottenuto %v", err)
	}
}
