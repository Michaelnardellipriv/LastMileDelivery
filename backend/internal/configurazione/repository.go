package configurazione

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lastmiledelivery/backend/internal/database"
	"lastmiledelivery/backend/internal/errori"
	"lastmiledelivery/backend/internal/interno"
)

// anagrafe: sedi e motivi sono nel database globale (servizio utenti).
type anagrafe interface {
	Risolvi(ctx context.Context, r interno.Richiesta) (interno.Risposta, error)
	MotiviAttivi(ctx context.Context) ([]string, error)
}

type Repository struct {
	db       *database.Gruppi
	anagrafe anagrafe
}

// NuovoRepository: db sono i database delle spedizioni (uno per gruppo di sedi); le
// impostazioni di una sede stanno nel database del suo gruppo. I motivi, uguali per tutte
// le sedi, sono nel database globale: si chiedono al servizio utenti (/interno/motivi).
func NuovoRepository(db *database.Gruppi, a anagrafe) *Repository {
	return &Repository{db: db, anagrafe: a}
}

// assicuraImpostazioni: la sede nasce nel database globale, la sua riga di impostazioni
// qui si crea (con i valori predefiniti) la prima volta che serve. Una sede che non
// esiste risponde 404.
func (r *Repository) assicuraImpostazioni(ctx context.Context, db *pgxpool.Pool, idSede int64) error {
	var presente bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM impostazioni WHERE id_sede = $1)`, idSede).Scan(&presente); err != nil || presente {
		return err
	}
	ris, err := r.anagrafe.Risolvi(ctx, interno.Richiesta{Sedi: []int64{idSede}})
	if err != nil {
		return err
	}
	if _, ok := ris.Sedi[idSede]; !ok {
		return errSedeNonTrovata
	}
	_, err = db.Exec(ctx, `INSERT INTO impostazioni (id_sede) VALUES ($1) ON CONFLICT (id_sede) DO NOTHING`, idSede)
	return err
}

var errSedeNonTrovata = &errori.NonTrovato{Messaggio: "sede non trovata"}

const colonneImpostazioni = `
	id_sede, giorni_visibilita_cliente, max_tentativi_ritiro, max_tentativi_consegna,
	intervallo_posizione_sec`

func (i *Impostazioni) campi() []any {
	return []any{&i.IDSede, &i.GiorniVisibilitaCliente, &i.MaxTentativiRitiro, &i.MaxTentativiConsegna,
		&i.IntervalloPosizioneSec}
}

// Regole legge le impostazioni della sede e i motivi attivi: la usano tutte le operazioni
// sulle spedizioni, così una modifica dell'amministratore vale subito.
func (r *Repository) Regole(ctx context.Context, idSede int64) (Regole, error) {
	db, err := r.db.PerSede(ctx, idSede)
	if err != nil {
		return Regole{}, err
	}
	if err := r.assicuraImpostazioni(ctx, db, idSede); err != nil {
		return Regole{}, err
	}
	var reg Regole
	err = db.QueryRow(ctx, `SELECT `+colonneImpostazioni+` FROM impostazioni WHERE id_sede = $1`, idSede).
		Scan(reg.campi()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Regole{}, errSedeNonTrovata
	}
	if err != nil {
		return Regole{}, err
	}
	if reg.Motivi, err = r.anagrafe.MotiviAttivi(ctx); err != nil {
		return Regole{}, err
	}
	return reg, nil
}

func (r *Repository) AggiornaImpostazioni(ctx context.Context, idSede int64, m ModificaImpostazioni) (Impostazioni, error) {
	db, err := r.db.PerSede(ctx, idSede)
	if err != nil {
		return Impostazioni{}, err
	}
	if err := r.assicuraImpostazioni(ctx, db, idSede); err != nil {
		return Impostazioni{}, err
	}
	var imp Impostazioni
	err = db.QueryRow(ctx, `
		UPDATE impostazioni SET
			giorni_visibilita_cliente  = COALESCE($2, giorni_visibilita_cliente),
			max_tentativi_ritiro       = COALESCE($3, max_tentativi_ritiro),
			max_tentativi_consegna     = COALESCE($4, max_tentativi_consegna),
			intervallo_posizione_sec   = COALESCE($5, intervallo_posizione_sec)
		WHERE id_sede = $1
		RETURNING `+colonneImpostazioni,
		idSede, m.GiorniVisibilitaCliente, m.MaxTentativiRitiro, m.MaxTentativiConsegna, m.IntervalloPosizioneSec,
	).Scan(imp.campi()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Impostazioni{}, errSedeNonTrovata
	}
	return imp, err
}

var _ archivio = (*Repository)(nil)
