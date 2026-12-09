// Package motivi gestisce l'elenco dei motivi pubblici di tentativi falliti, annullamenti
// e perdite (es. "destinatario assente"). L'elenco è UNICO per tutte le sedi e sta nel
// database globale (servizio utenti):
//   - l'amministratore lo gestisce con /api/impostazioni/motivi;
//   - le app lo mostrano nei menu a tendina con /api/motivi;
//   - il servizio spedizioni legge i motivi attivi con /interno/motivi per controllare il
//     motivo di ogni tentativo fallito e di ogni annullamento o perdita.
//
// Un motivo non si cancella né si rinomina: si disattiva, così le note che lo citano (le
// note salvano il testo del motivo) restano leggibili.
package motivi

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"lastmiledelivery/backend/internal/errori"
	"lastmiledelivery/backend/internal/identita"
)

const maxDescrizione = 100

type Motivo struct {
	ID          int64
	Descrizione string
	Attivo      bool
	CreatoIl    time.Time
}

type archivio interface {
	Motivi(ctx context.Context) ([]Motivo, error)
	MotiviAttivi(ctx context.Context) ([]string, error)
	CreaMotivo(ctx context.Context, descrizione string) (Motivo, error)
	ImpostaMotivoAttivo(ctx context.Context, id int64, attivo bool) (Motivo, error)
}

type Servizio struct {
	archivio archivio
}

func NuovoServizio(a archivio) *Servizio {
	return &Servizio{archivio: a}
}

func soloAmministratore(r identita.Richiedente) error {
	if r.Ruolo != identita.Amministratore {
		return &errori.NonAutorizzato{Messaggio: "solo un amministratore può gestire i motivi"}
	}
	return nil
}

// MotiviAttivi è l'elenco per i menu a tendina: lo leggono tutti gli utenti autenticati.
func (s *Servizio) MotiviAttivi(ctx context.Context) ([]string, error) {
	return s.archivio.MotiviAttivi(ctx)
}

// Motivi restituisce tutti i motivi, anche quelli disattivati.
func (s *Servizio) Motivi(ctx context.Context, r identita.Richiedente) ([]Motivo, error) {
	if err := soloAmministratore(r); err != nil {
		return nil, err
	}
	return s.archivio.Motivi(ctx)
}

func (s *Servizio) CreaMotivo(ctx context.Context, r identita.Richiedente, descrizione *string) (Motivo, error) {
	if err := soloAmministratore(r); err != nil {
		return Motivo{}, err
	}
	e := &errori.Validazione{}
	var testo string
	if descrizione != nil {
		testo = strings.Join(strings.Fields(*descrizione), " ")
	}
	switch {
	case testo == "":
		e.Aggiungi("descrizione", "obbligatoria")
	case utf8.RuneCountInString(testo) > maxDescrizione:
		e.Aggiungi("descrizione", fmt.Sprintf("al massimo %d caratteri", maxDescrizione))
	}
	if err := e.Err(); err != nil {
		return Motivo{}, err
	}
	return s.archivio.CreaMotivo(ctx, testo)
}

func (s *Servizio) ImpostaMotivoAttivo(ctx context.Context, r identita.Richiedente, id int64, attivo *bool) (Motivo, error) {
	if err := soloAmministratore(r); err != nil {
		return Motivo{}, err
	}
	if attivo == nil {
		e := &errori.Validazione{}
		e.Aggiungi("attivo", "obbligatorio")
		return Motivo{}, e
	}
	return s.archivio.ImpostaMotivoAttivo(ctx, id, *attivo)
}
