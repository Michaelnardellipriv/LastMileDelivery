package database

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	CodiceChiaveEsterna = "23503"
	CodiceUnicita       = "23505"
)
//
func Collega(ctx context.Context, connessione string) (*pgxpool.Pool, error) {
	//se il collegamento al db richiede piu di 5 sec viene abortito
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	//ottengo il pool delle connessioni 
	db, err := Prepara(ctx, connessione)
	if err != nil {
		return nil, err
	}
	//pingo il db per vedere se è raggiungibile 
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, err
	}
	//stampo nei log se l'utente che uso nelbackend per la connessione a db ignora la row level security
	avvisaSeIgnoraRLS(ctx, db)
	return db, nil
}


func Prepara(ctx context.Context, connessione string) (*pgxpool.Pool, error) {
	//creo un oggetto pool con la stringa di connessione 
	cfg, err := pgxpool.ParseConfig(connessione)
	if err != nil {
		return nil, err
	}
	// un host che non risponde (nodo spento) non deve tenere ferma una richiesta a lungo
	// metto un timeout di connessione di 5 sec dopo 5 sec che il db è spento e irraggiungibile la connessione viene chiusa 
	if cfg.ConnConfig.ConnectTimeout == 0 {
		cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	}
	
	//funzione che viene eseguita ogni volta che viene presa una connessione dal pool e imposta la row level security
	cfg.PrepareConn = func(ctx context.Context, conn *pgx.Conn) (bool, error) {
		tutte, sede := AmbitoDalContesto(ctx).variabili()
		_, err := conn.Exec(ctx, `SELECT set_config('app.tutte_le_sedi', $1, false), set_config('app.id_sede', $2, false)`,
			tutte, sede)
		return err == nil, err
	}
	//apro il pool di connsessioni e lo restituisco 
	return pgxpool.NewWithConfig(ctx, cfg)
}

//funzione che controlla se l'utente bypassa la row level security o perche è super utente del db oppure perche ha ottenuto il permesso
func avvisaSeIgnoraRLS(ctx context.Context, db *pgxpool.Pool) {
	var ignora bool
	var utente string
	err := db.QueryRow(ctx, `SELECT current_user, rolsuper OR rolbypassrls FROM pg_roles WHERE rolname = current_user`).
		Scan(&utente, &ignora)
	if err == nil && ignora {
		log.Printf("ATTENZIONE: l'utente del database %q è superutente o ha BYPASSRLS: la Row-Level Security sulle sedi "+
			"non vale. Usate in DATABASE_URL l'utente del backend (db/ruolo_applicazione.sh)", utente)
	}
}

// Ambito dice a PostgreSQL quali sedi può vedere la richiesta: tutte (amministratori e
// clienti) oppure una sola (operatori e corrieri). L'ambito zero non vede nessuna sede.
type Ambito struct {
	TutteLeSedi bool
	IDSede      int64
}

func TutteLeSedi() Ambito { return Ambito{TutteLeSedi: true} }

func SoloSede(id int64) Ambito { return Ambito{IDSede: id} }

// Ammette dice se l'ambito comprende la sede indicata.
func (a Ambito) Ammette(idSede int64) bool {
	return a.TutteLeSedi || (a.IDSede > 0 && a.IDSede == idSede)
}
//funzione che estrae dall ambito gli id delle sedi a cui fa riferimento la richiesta
func (a Ambito) variabili() (tutte, sede string) {
	if a.TutteLeSedi {
		return "si", ""
	}
	if a.IDSede > 0 {
		return "", strconv.FormatInt(a.IDSede, 10)
	}
	return "", ""
}

type chiaveAmbito struct{}

//inserisce nel contesto le sedi che puo vedere quel utente
func ConAmbito(ctx context.Context, a Ambito) context.Context {
	return context.WithValue(ctx, chiaveAmbito{}, a)
}

//funzione che estrae ambito dal context e lo converte nell oggetto ambito
//che indica la sede a cui deve far riferimento la richiest http che mando
func AmbitoDalContesto(ctx context.Context) Ambito {
	a, _ := ctx.Value(chiaveAmbito{}).(Ambito)
	return a
}

//funzione che restituisce true se l'errore del db è dovuto da un timeout o se non è piu raggiungibile  
func NonDisponibile(err error) bool {
	var errConnessione *pgconn.ConnectError
	return errors.As(err, &errConnessione) ||
		errors.Is(err, context.DeadlineExceeded) ||
		pgconn.Timeout(err)
}

func ErroreVincolo(err error) (codice, vincolo string, ok bool) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return "", "", false
	}
	return pgErr.Code, pgErr.ConstraintName, true
}
