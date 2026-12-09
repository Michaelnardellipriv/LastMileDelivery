package spedizioni_test

import (
	"context"
	"errors"
	"testing"

	"lastmiledelivery/backend/internal/configurazione"
	"lastmiledelivery/backend/internal/database"
	"lastmiledelivery/backend/internal/errori"
	"lastmiledelivery/backend/internal/identita"
	"lastmiledelivery/backend/internal/spedizioni"
)

// Unit test di PATCH /api/spedizioni/{id}/stato: le regole del servizio, con un archivio
// finto al posto del database.

const sedeTrento = 10

var (
	operatore = identita.Richiedente{Ruolo: identita.Operatore, ID: 1, IDSede: sedeTrento}
	corriere1 = identita.Richiedente{Ruolo: identita.Corriere, ID: 1, IDSede: sedeTrento}
	corriere2 = identita.Richiedente{Ruolo: identita.Corriere, ID: 2, IDSede: sedeTrento}
)

// regole: i valori predefiniti della tabella impostazioni e i motivi usati nei test.
type regole struct{}

func (regole) Regole(context.Context, int64) (configurazione.Regole, error) {
	return configurazione.Regole{
		Impostazioni: configurazione.Impostazioni{GiorniVisibilitaCliente: 30, MaxTentativiRitiro: 3, MaxTentativiConsegna: 3},
		Motivi:       []string{"richiesta del mittente", "destinatario assente"},
	}, nil
}

// archivio finto: Aggiorna applica la decisione del servizio alla spedizione attuale e
// ricorda la modifica decisa. Le altre funzioni non servono al cambio di stato.
type archivio struct {
	attuale spedizioni.Spedizione
	decisa  spedizioni.Modifica
}

func (a *archivio) Aggiorna(_ context.Context, _ database.Ambito, _ int64, _ identita.Richiedente,
	decidi func(spedizioni.Spedizione) (spedizioni.Modifica, error)) (spedizioni.Spedizione, bool, error) {
	m, err := decidi(a.attuale)
	a.decisa = m
	return a.attuale, err == nil, err
}

func (a *archivio) Crea(context.Context, int64, int64, spedizioni.NuovaSpedizione) (spedizioni.Spedizione, error) {
	panic("non usata")
}
func (a *archivio) Elenca(context.Context, database.Ambito, spedizioni.Visibilita, spedizioni.FiltroElenco) ([]spedizioni.VoceElenco, error) {
	panic("non usata")
}
func (a *archivio) Conta(context.Context, database.Ambito, spedizioni.Visibilita, spedizioni.FiltroElenco) (int, error) {
	panic("non usata")
}
func (a *archivio) Storico(context.Context, database.Ambito, int64) ([]spedizioni.VoceStorico, error) {
	panic("non usata")
}
func (a *archivio) Dettaglio(context.Context, database.Ambito, spedizioni.Visibilita, int64) (spedizioni.DettaglioSpedizione, error) {
	panic("non usata")
}
func (a *archivio) AggiungiNota(context.Context, database.Ambito, int64, identita.Richiedente, string,
	func(spedizioni.Spedizione) error) (spedizioni.Nota, error) {
	panic("non usata")
}
func (a *archivio) SedeCorriere(context.Context, int64) (int64, bool, error) {
	panic("non usata")
}

func p[T any](v T) *T { return &v }

// inStato: una spedizione nello stato indicato, affidata al corriere 1 se lo stato lo prevede.
func inStato(stato spedizioni.Stato) *archivio {
	s := spedizioni.Spedizione{ID: 10, Stato: stato, IDIndirizzoRitiro: 1, IDIndirizzoSpedizione: 2}
	if stato != spedizioni.Creata && stato != spedizioni.Annullata {
		s.IDCorriere = p(int64(1))
	}
	return &archivio{attuale: s}
}

func cambia(a *archivio, chi identita.Richiedente, c spedizioni.CambioStato) error {
	_, err := spedizioni.NuovoServizio(a, regole{}).CambiaStato(context.Background(), chi, a.attuale.ID, c)
	return err
}

func tipoErrore(err error) string {
	var v *errori.Validazione
	var na *errori.NonAutorizzato
	var c *errori.Conflitto
	switch {
	case err == nil:
		return "nessuno"
	case errors.As(err, &v):
		return "400"
	case errors.As(err, &na):
		return "403"
	case errors.As(err, &c):
		return "409"
	}
	return err.Error()
}

// Happy path: il corriere assegnato ritira la spedizione.
func TestCambioStatoCorriereRitira(t *testing.T) {
	a := inStato(spedizioni.Assegnata)
	if err := cambia(a, corriere1, spedizioni.CambioStato{Stato: spedizioni.Ritirata}); err != nil || a.decisa.NuovoStato != spedizioni.Ritirata {
		t.Fatalf("il corriere assegnato ritira: %+v %v", a.decisa, err)
	}
}

// Happy path: l'operatore annulla una spedizione creata, con motivo e nota.
func TestCambioStatoOperatoreAnnulla(t *testing.T) {
	a := inStato(spedizioni.Creata)
	annulla := spedizioni.CambioStato{Stato: spedizioni.Annullata, Motivo: p("richiesta del mittente"), Nota: p("il negozio ha chiamato")}
	if err := cambia(a, operatore, annulla); err != nil || a.decisa.NuovoStato != spedizioni.Annullata {
		t.Fatalf("l'operatore annulla una spedizione creata: %+v %v", a.decisa, err)
	}
}

// Caso negativo: da "assegnata" non si salta a "consegnata", 409.
func TestCambioStatoNonAmmesso(t *testing.T) {
	err := cambia(inStato(spedizioni.Assegnata), corriere1, spedizioni.CambioStato{Stato: spedizioni.Consegnata})
	if tipoErrore(err) != "409" {
		t.Fatalf("da assegnata non si passa a consegnata: atteso 409, ottenuto %v", err)
	}
}

// Caso negativo: un corriere diverso da quello assegnato non può ritirare, 403.
func TestCambioStatoCorriereNonAssegnato(t *testing.T) {
	err := cambia(inStato(spedizioni.Assegnata), corriere2, spedizioni.CambioStato{Stato: spedizioni.Ritirata})
	if tipoErrore(err) != "403" {
		t.Fatalf("la spedizione è del corriere 1: atteso 403, ottenuto %v", err)
	}
}

// Caso negativo: annullare senza motivo né nota, 400.
func TestCambioStatoAnnullaSenzaMotivo(t *testing.T) {
	err := cambia(inStato(spedizioni.Creata), operatore, spedizioni.CambioStato{Stato: spedizioni.Annullata})
	if tipoErrore(err) != "400" {
		t.Fatalf("annullata richiede motivo e nota: atteso 400, ottenuto %v", err)
	}
}
