package anagrafiche

import (
	"context"

	"lastmiledelivery/backend/internal/autenticazione"
	"lastmiledelivery/backend/internal/errori"
	"lastmiledelivery/backend/internal/identita"
)

// Utente è un corriere, un operatore logistico o un cliente, gestito
// dall'amministratore (i dati dei clienti li modifica anche l'operatore).
// ID è l'id dell'utente (tabella utenti), IDRuolo quello nella tabella del ruolo
// (corrieri, operatori_logistici o clienti), cioè l'id usato nelle spedizioni.
// Destinatario c'è solo per i clienti: true se il cliente è stato destinatario di
// almeno una spedizione (accede all'app), false se è solo mittente.
// IDSede e NomeSede ci sono solo per corrieri e operatori (la sede in cui lavorano): i
// clienti non hanno sede, spediscono e ricevono in qualunque città.
type Utente struct {
	ID           int64
	Ruolo        identita.Ruolo
	IDRuolo      int64
	IDSede       *int64
	NomeSede     *string
	Nome         string
	Cognome      string
	Email        string
	Prefisso     string
	NrTelefono   string
	Attivo       bool
	Destinatario *bool
}

// soloMittente: un cliente che non è mai stato destinatario non accede all'app.
func (u Utente) soloMittente() bool {
	return u.Ruolo == identita.Cliente && (u.Destinatario == nil || !*u.Destinatario)
}

type NuovoUtente struct {
	Ruolo *string
	// sede in cui lavora il corriere o l'operatore (obbligatoria)
	IDSede *int64
	NuovoCliente
}

type EsitoUtente struct {
	Utente      Utente
	MailInviata bool
}

// ModificaUtente contiene i campi da cambiare (nil = invariato).
type ModificaUtente struct {
	Nome       *string
	Cognome    *string
	Prefisso   *string
	NrTelefono *string
	Email      *string
	Password   *string
	Attivo     *bool
	// sposta il corriere o l'operatore in un'altra sede
	IDSede *int64
}

func (m ModificaUtente) vuota() bool {
	return m.Nome == nil && m.Cognome == nil && m.Prefisso == nil && m.NrTelefono == nil &&
		m.Email == nil && m.Password == nil && m.Attivo == nil && m.IDSede == nil
}

// DatiUtente sono i campi già validati da salvare; la password è già l'hash.
type DatiUtente struct {
	Nome       *string
	Cognome    *string
	Prefisso   *string
	NrTelefono *string
	Email      *string
	PwdHash    *string
	Attivo     *bool
	IDSede     *int64
}

type RicercaUtenti struct {
	Ricerca
	Ruolo  *identita.Ruolo
	Attivo *bool
}

// ruoliGestiti sono i ruoli che l'amministratore crea: i clienti li crea l'operatore.
var ruoliGestiti = map[identita.Ruolo]string{
	identita.Corriere:  "corriere",
	identita.Operatore: "operatore logistico",
}

// ruoliInElenco sono i ruoli di GET /api/utenti e di PATCH /api/utenti/{id}.
var ruoliInElenco = map[identita.Ruolo]string{
	identita.Corriere:  "corriere",
	identita.Operatore: "operatore logistico",
	identita.Cliente:   "cliente",
}

// operatoreOAmministratore: chi può modificare un utente (l'operatore solo i dati dei clienti)
func operatoreOAmministratore(r identita.Richiedente) error {
	if r.Ruolo != identita.Amministratore && r.Ruolo != identita.Operatore {
		return &errori.NonAutorizzato{Messaggio: "solo amministratori e operatori logistici possono modificare gli utenti"}
	}
	return nil
}

func soloAmministratore(r identita.Richiedente, azione string) error {
	if r.Ruolo != identita.Amministratore {
		return &errori.NonAutorizzato{Messaggio: "solo un amministratore può " + azione}
	}
	return nil
}

// controllaSede: corrieri e operatori lavorano sempre per una sede.
func controllaSede(e *errori.Validazione, idSede *int64, obbligatoria bool) {
	switch {
	case idSede == nil && obbligatoria:
		e.Aggiungi("id_sede", "obbligatoria: la sede in cui lavora il corriere o l'operatore")
	case idSede != nil && *idSede <= 0:
		e.Aggiungi("id_sede", "deve essere un id positivo")
	}
}

func controllaRuolo(e *errori.Validazione, ruolo *string, obbligatorio bool) *identita.Ruolo {
	if ruolo == nil {
		if obbligatorio {
			e.Aggiungi("ruolo", "obbligatorio: corriere oppure operatore")
		}
		return nil
	}
	r := identita.Ruolo(*ruolo)
	if _, ok := ruoliGestiti[r]; !ok {
		e.Aggiungi("ruolo", "valore non previsto: ammessi corriere, operatore")
		return nil
	}
	return &r
}

func controllaRuoloElenco(e *errori.Validazione, ruolo *string) *identita.Ruolo {
	if ruolo == nil {
		return nil
	}
	r := identita.Ruolo(*ruolo)
	if _, ok := ruoliInElenco[r]; !ok {
		e.Aggiungi("ruolo", "valore non previsto: ammessi corriere, operatore, cliente")
		return nil
	}
	return &r
}

// CercaUtenti restituisce corrieri, operatori e clienti, attivi e disattivati, con il
// totale; ric.IDSede filtra corrieri e operatori di una sede (i clienti non hanno sede,
// quindi con il filtro non compaiono).
func (s *Servizio) CercaUtenti(ctx context.Context, r identita.Richiedente, ric Ricerca, ruolo *string, attivo *bool) ([]Utente, int, error) {
	if err := soloAmministratore(r, "consultare gli utenti"); err != nil {
		return nil, 0, err
	}
	if err := validaRicerca(ric); err != nil {
		return nil, 0, err
	}
	if _, err := limitaAllaSede(r, ric); err != nil {
		return nil, 0, err
	}
	e := &errori.Validazione{}
	filtro := RicercaUtenti{Ricerca: ric, Ruolo: controllaRuoloElenco(e, ruolo), Attivo: attivo}
	if err := e.Err(); err != nil {
		return nil, 0, err
	}
	return s.archivio.CercaUtenti(ctx, filtro)
}

// CreaUtente crea un corriere o un operatore con la password scelta dall'amministratore.
func (s *Servizio) CreaUtente(ctx context.Context, r identita.Richiedente, n NuovoUtente) (EsitoUtente, error) {
	if err := soloAmministratore(r, "creare corrieri e operatori"); err != nil {
		return EsitoUtente{}, err
	}
	e := &errori.Validazione{}
	ruolo := controllaRuolo(e, n.Ruolo, true)
	controllaSede(e, n.IDSede, true)
	c := validaPersona(e, n.NuovoCliente)
	if err := e.Err(); err != nil {
		return EsitoUtente{}, err
	}
	hash, err := s.preparaCredenziali(ctx, c.Email, *n.Password)
	if err != nil {
		return EsitoUtente{}, err
	}
	creato, err := s.archivio.CreaUtente(ctx, *ruolo, *n.IDSede, c, hash)
	if err != nil {
		return EsitoUtente{}, err
	}
	mail := s.inviaCredenziali(ctx, creato.Nome, creato.Email, *n.Password,
		"Veloce24 ha creato il tuo account da "+ruoliGestiti[creato.Ruolo]+".")
	return EsitoUtente{Utente: creato, MailInviata: mail}, nil
}

// ModificaUtente cambia solo i campi presenti di un corriere, di un operatore o di un
// cliente.
//   - L'amministratore cambia dati, password e stato di tutti; di un cliente solo
//     mittente (non accede all'app) solo i dati.
//   - L'operatore cambia solo i dati dei clienti: niente password né disattivazione.
//
// Con attivo=false l'utente non entra più e i token che ha già smettono di valere; un
// corriere disattivato non riceve nuove spedizioni, un cliente disattivato non può
// essere destinatario di nuove spedizioni. Con una nuova password, l'utente la riceve
// per mail. Con id_sede l'amministratore sposta un corriere o un operatore in un'altra
// sede attiva; un corriere con spedizioni ancora aperte non si sposta.
func (s *Servizio) ModificaUtente(ctx context.Context, r identita.Richiedente, idUtente int64, m ModificaUtente) (Utente, error) {
	switch r.Ruolo {
	case identita.Amministratore:
	case identita.Operatore:
		if m.Attivo != nil || m.Password != nil || m.IDSede != nil {
			return Utente{}, &errori.NonAutorizzato{Messaggio: "solo un amministratore può disattivare un utente, reimpostarne la password o cambiarne la sede"}
		}
	default:
		return Utente{}, operatoreOAmministratore(r)
	}
	e := &errori.Validazione{}
	if m.vuota() {
		e.Aggiungi("corpo", "indicare almeno un campo da modificare")
		return Utente{}, e
	}
	campo := func(nome string, v *string, massimo int) *string {
		if v == nil {
			return nil
		}
		t := testo(e, nome, v, massimo)
		return &t
	}
	d := DatiUtente{
		Nome:       campo("nome", m.Nome, 100),
		Cognome:    campo("cognome", m.Cognome, 100),
		Prefisso:   campo("prefisso", m.Prefisso, 5),
		NrTelefono: campo("nr_telefono", m.NrTelefono, 15),
		Email:      campo("email", m.Email, 254),
		Attivo:     m.Attivo,
		IDSede:     m.IDSede,
	}
	controllaSede(e, m.IDSede, false)
	valore := func(v *string) string {
		if v == nil {
			return ""
		}
		return *v
	}
	controllaFormati(e, Cliente{Prefisso: valore(d.Prefisso), NrTelefono: valore(d.NrTelefono), Email: valore(d.Email)})
	if m.Password != nil {
		autenticazione.ControllaPassword(e, "password", m.Password)
	}
	if err := e.Err(); err != nil {
		return Utente{}, err
	}

	bersaglio, err := s.archivio.UtentePerID(ctx, idUtente)
	if err != nil {
		return Utente{}, err
	}
	if r.Ruolo == identita.Operatore && bersaglio.Ruolo != identita.Cliente {
		return Utente{}, &errori.NonAutorizzato{Messaggio: "l'operatore logistico può modificare solo i dati dei clienti"}
	}
	if bersaglio.soloMittente() && (m.Attivo != nil || m.Password != nil) {
		return Utente{}, &errori.Conflitto{Messaggio: "un cliente solo mittente non accede all'app: si possono modificare solo i dati"}
	}
	if bersaglio.Ruolo == identita.Cliente && m.IDSede != nil {
		e.Aggiungi("id_sede", "i clienti non hanno una sede: la sede si cambia solo a corrieri e operatori")
		return Utente{}, e
	}

	if d.Email != nil {
		usata, err := s.archivio.EmailUsata(ctx, *d.Email, idUtente)
		if err != nil {
			return Utente{}, err
		}
		if usata {
			return Utente{}, errEmailUsata
		}
	}
	if m.Password != nil {
		hash, err := autenticazione.HashPassword(*m.Password)
		if err != nil {
			return Utente{}, err
		}
		d.PwdHash = &hash
	}
	u, err := s.archivio.ModificaUtente(ctx, idUtente, d)
	if err != nil {
		return Utente{}, err
	}
	if m.Password != nil {
		s.inviaCredenziali(ctx, u.Nome, u.Email, *m.Password,
			"L'amministratore di Veloce24 ha reimpostato la password del tuo account da "+ruoliInElenco[u.Ruolo]+".")
	}
	return u, nil
}
