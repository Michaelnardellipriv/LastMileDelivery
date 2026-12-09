package spedizioni_test

import (
	"context"
	"testing"

	"lastmiledelivery/backend/internal/spedizioni"
)

// Unit test di UC8: il corriere non riesce a consegnare e registra un tentativo
// (POST /api/spedizioni/{id}/tentativi), poi l'operatore riporta la spedizione in
// "ritirata" (PATCH /api/spedizioni/{id}/stato).

func tentativoConsegna() spedizioni.TentativoFallito {
	return spedizioni.TentativoFallito{Tipo: spedizioni.TentativoConsegna,
		Motivo: p("destinatario assente"), Nota: p("citofono senza risposta")}
}

// inConsegna: spedizione in consegna al corriere 1, con i tentativi già falliti e
// l'indicazione se in questa uscita ne è già stato registrato uno.
func inConsegna(falliti int, tentativoInUscita bool) *archivio {
	a := inStato(spedizioni.InConsegna)
	a.attuale.TentativiConsegnaFalliti = falliti
	a.attuale.TentativoInUscita = tentativoInUscita
	return a
}

func registra(a *archivio, t spedizioni.TentativoFallito) error {
	_, err := spedizioni.NuovoServizio(a, regole{}).RegistraTentativo(context.Background(), corriere1, a.attuale.ID, t)
	return err
}

// Happy path: al primo tentativo fallito la spedizione resta "in consegna", con il tentativo e la nota.
func TestTentativoConsegnaRegistrato(t *testing.T) {
	a := inConsegna(0, false)
	if err := registra(a, tentativoConsegna()); err != nil || a.decisa.NuovoStato != spedizioni.InConsegna ||
		a.decisa.Tentativo != spedizioni.TentativoConsegna || a.decisa.Nota == nil {
		t.Fatalf("primo tentativo fallito: resta in consegna con tentativo e nota: %+v %v", a.decisa, err)
	}
}

// Happy path: dopo il tentativo fallito l'operatore riporta la spedizione in "ritirata".
func TestRientroInRitirataDopoIlTentativo(t *testing.T) {
	a := inConsegna(1, true)
	if err := cambia(a, operatore, spedizioni.CambioStato{Stato: spedizioni.Ritirata}); err != nil || a.decisa.NuovoStato != spedizioni.Ritirata {
		t.Fatalf("l'operatore riporta in ritirata dopo il tentativo: %+v %v", a.decisa, err)
	}
}

// Caso limite: al terzo tentativo fallito la spedizione diventa "non consegnata".
func TestTerzoTentativoNonConsegnata(t *testing.T) {
	a := inConsegna(2, false)
	if err := registra(a, tentativoConsegna()); err != nil || a.decisa.NuovoStato != spedizioni.NonConsegnata {
		t.Fatalf("terzo tentativo: atteso non consegnata, ottenuto %+v %v", a.decisa, err)
	}
}

// Caso negativo: tentativo senza motivo né nota, 400.
func TestTentativoSenzaMotivoENota(t *testing.T) {
	err := registra(inConsegna(0, false), spedizioni.TentativoFallito{Tipo: spedizioni.TentativoConsegna})
	if tipoErrore(err) != "400" {
		t.Fatalf("motivo e nota sono obbligatori: atteso 400, ottenuto %v", err)
	}
}

// Caso negativo: un corriere diverso da quello assegnato non registra il tentativo, 403.
func TestTentativoCorriereNonAssegnato(t *testing.T) {
	a := inConsegna(0, false)
	_, err := spedizioni.NuovoServizio(a, regole{}).RegistraTentativo(context.Background(), corriere2, a.attuale.ID, tentativoConsegna())
	if tipoErrore(err) != "403" {
		t.Fatalf("la spedizione è del corriere 1: atteso 403, ottenuto %v", err)
	}
}

// Caso negativo: senza un tentativo fallito in questa uscita non si torna in "ritirata", 409.
func TestRientroSenzaTentativo(t *testing.T) {
	err := cambia(inConsegna(0, false), operatore, spedizioni.CambioStato{Stato: spedizioni.Ritirata})
	if tipoErrore(err) != "409" {
		t.Fatalf("rientro senza tentativo: atteso 409, ottenuto %v", err)
	}
}

// Caso negativo: il rientro in "ritirata" lo fa l'operatore, non il corriere, 403.
func TestRientroFattoDalCorriere(t *testing.T) {
	err := cambia(inConsegna(1, true), corriere1, spedizioni.CambioStato{Stato: spedizioni.Ritirata})
	if tipoErrore(err) != "403" {
		t.Fatalf("solo l'operatore riporta in ritirata: atteso 403, ottenuto %v", err)
	}
}

// Caso negativo: un secondo tentativo nella stessa uscita, 409.
func TestSecondoTentativoNellaStessaUscita(t *testing.T) {
	if err := registra(inConsegna(1, true), tentativoConsegna()); tipoErrore(err) != "409" {
		t.Fatalf("un solo tentativo per uscita: atteso 409, ottenuto %v", err)
	}
}
