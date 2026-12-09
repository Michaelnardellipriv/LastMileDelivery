package motivi

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lastmiledelivery/backend/internal/database"
	"lastmiledelivery/backend/internal/errori"
)

// Repository: la tabella motivi del database globale.
type Repository struct {
	db *pgxpool.Pool
}

func NuovoRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selezioneMotivo = `SELECT id, descrizione, attivo, creato_il FROM motivi`

func scansionaMotivo(riga pgx.CollectableRow) (Motivo, error) {
	var m Motivo
	err := riga.Scan(&m.ID, &m.Descrizione, &m.Attivo, &m.CreatoIl)
	return m, err
}

func (r *Repository) MotiviAttivi(ctx context.Context) ([]string, error) {
	var motivi []string
	err := r.db.QueryRow(ctx, `SELECT COALESCE(array_agg(descrizione ORDER BY id), '{}') FROM motivi WHERE attivo`).Scan(&motivi)
	return motivi, err
}

func (r *Repository) Motivi(ctx context.Context) ([]Motivo, error) {
	righe, err := r.db.Query(ctx, selezioneMotivo+` ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(righe, scansionaMotivo)
}

func (r *Repository) CreaMotivo(ctx context.Context, descrizione string) (Motivo, error) {
	righe, err := r.db.Query(ctx, `
		INSERT INTO motivi (descrizione) VALUES ($1)
		RETURNING id, descrizione, attivo, creato_il`, descrizione)
	if err != nil {
		return Motivo{}, err
	}
	m, err := pgx.CollectExactlyOneRow(righe, scansionaMotivo)
	if codice, vincolo, ok := database.ErroreVincolo(err); ok && codice == database.CodiceUnicita && vincolo == "uq_motivi_descrizione" {
		return Motivo{}, &errori.Conflitto{
			Messaggio: "esiste già un motivo con questa descrizione: se è disattivato, riattivarlo con PATCH /api/impostazioni/motivi/{id}",
			Dettagli:  []errori.ErroreCampo{{Campo: "descrizione", Messaggio: "già presente"}},
		}
	}
	return m, err
}

func (r *Repository) ImpostaMotivoAttivo(ctx context.Context, id int64, attivo bool) (Motivo, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Motivo{}, err
	}
	defer tx.Rollback(ctx)

	// Il blocco sui motivi attivi mette in fila due disattivazioni contemporanee:
	// senza, entrambe vedrebbero un altro motivo attivo e l'elenco resterebbe vuoto.
	righe, err := tx.Query(ctx, `SELECT id FROM motivi WHERE attivo FOR UPDATE`)
	if err != nil {
		return Motivo{}, err
	}
	attivi, err := pgx.CollectRows(righe, pgx.RowTo[int64])
	if err != nil {
		return Motivo{}, err
	}
	if !attivo && len(attivi) == 1 && attivi[0] == id {
		return Motivo{}, &errori.Conflitto{Messaggio: "è l'ultimo motivo attivo: crearne o riattivarne un altro prima di disattivarlo"}
	}

	righe, err = tx.Query(ctx, `
		UPDATE motivi SET attivo = $2 WHERE id = $1
		RETURNING id, descrizione, attivo, creato_il`, id, attivo)
	if err != nil {
		return Motivo{}, err
	}
	m, err := pgx.CollectExactlyOneRow(righe, scansionaMotivo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Motivo{}, &errori.NonTrovato{Messaggio: "motivo non trovato"}
	}
	if err != nil {
		return Motivo{}, err
	}
	return m, tx.Commit(ctx)
}

var _ archivio = (*Repository)(nil)
