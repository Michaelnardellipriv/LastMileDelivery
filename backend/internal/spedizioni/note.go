package spedizioni

import (
	"context"
	"slices"
	"strings"
	"time"

	"lastmiledelivery/backend/internal/errori"
	"lastmiledelivery/backend/internal/identita"
)

type Nota struct {
	ID          int64
	Testo       string
	IsInterna   bool
	Motivo      *string
	CreataIl    time.Time
	IDOperatore *int64
	IDCorriere  *int64
	// nome e cognome di chi ha scritto la nota
	NomeAutore    *string
	CognomeAutore *string
}

var statiNoteCorriere = []Stato{Ritirata, InConsegna}

func (s *Servizio) AggiungiNota(ctx context.Context, r identita.Richiedente, id int64, testo *string) (Nota, error) {
	if err := soloOperatoreOCorriere(r, "scrivere note"); err != nil {
		return Nota{}, err
	}
	e := &errori.Validazione{}
	controllaNota(e, testo, "obbligatoria")
	if err := e.Err(); err != nil {
		return Nota{}, err
	}
	return s.archivio.AggiungiNota(ctx, r.Ambito(), id, r, strings.TrimSpace(*testo), func(attuale Spedizione) error {
		if r.Ruolo != identita.Corriere {
			return nil
		}
		if !stessoCorriere(&r.ID, attuale.IDCorriere) {
			return &errori.NonAutorizzato{Messaggio: "la spedizione non è assegnata a te"}
		}
		if !slices.Contains(statiNoteCorriere, attuale.Stato) {
			return &errori.Conflitto{Messaggio: "il corriere può scrivere note solo su spedizioni ritirate o in consegna (stato attuale: \"" + attuale.Stato.String() + "\")"}
		}
		return nil
	})
}
