// Package avvio raccoglie ciò che serve ad avviare i servizi (cmd/utenti e
// cmd/spedizioni): lettura della configurazione dalle variabili
// d'ambiente, collegamento al database e spegnimento ordinato.
package avvio

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"lastmiledelivery/backend/internal/autenticazione"
	"lastmiledelivery/backend/internal/database"
	"lastmiledelivery/backend/internal/httpx"
	"lastmiledelivery/backend/internal/server"
)

//funzione per le variabili d'ambienete dove se la variabile è nulla o vuota restituisce il default passato come argomento
func Valore(chiave, predefinito string) string {
	if v := os.Getenv(chiave); v != "" {
		return v
	}
	return predefinito
}

// funzione per validare le variabili d'ambiente senza default 
func Obbligatoria(chiave string) (string, error) {
	v := os.Getenv(chiave)
	if v == "" {
		return "", fmt.Errorf("%s non impostata", chiave)
	}
	return v, nil
}

// Funzione che collega al main i segnali di ctrl c e stop di docker e k8s per fare in modo che il backend go venga avvisato e possa prima finire le poprie attività e poi spegnersi gracefully.
func Contesto() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// Config legge la configurazione comune ai due servizi.
func Config(ctx context.Context) (server.Config, error) {
	//setto una struct che contiene i cors ammessi
	cors, err := httpx.NuovoCORS(os.Getenv("CORS_ORIGIN"))
	if err != nil {
		return server.Config{}, err
	}
	
	//imposta la struct del token 
	firmatario, err := firmatarioToken()
	if err != nil {
		return server.Config{}, err
	}
	
	//setto la pwd interna ai microservizi che si chiamano 
	chiave, err := chiaveInterna()
	if err != nil {
		return server.Config{}, err
	}

	//imposto gli header per l'autenticazione nel ambiente dev
	ammettiHeaderID := Valore("IDENTITA_HEADER_SVILUPPO", "attiva") == "attiva"
	if ammettiHeaderID {
		log.Println("ATTENZIONE: accettati anche gli header X-Id-* senza login, solo per sviluppo (IDENTITA_HEADER_SVILUPPO=disattiva per spegnerli)")
	}
	//restituisco l'oggetto con le configurazioni del backend 
	return server.Config{
		Firmatario:    firmatario,
		ServizioEmail: servizioEmail(ammettiHeaderID),
		// pagina del FRONTEND a cui punta il link della mail: il servizio aggiunge "?token=<token>",
		// che l'app legge per chiedere la nuova password (auth/recupero_link.dart)
		LinkRecuperoPassword: Valore("LINK_RECUPERO_PASSWORD", "http://localhost:5173/"),
		AmmettiHeaderID:      ammettiHeaderID,
		CORS:                 cors,
		ChiaveInterna:        chiave,
		Contesto:             ctx,
	}, nil
}

// Database si collega al database indicato dalla variabile (es. DATABASE_URL).
func Database(ctx context.Context, variabile string) (*pgxpool.Pool, error) {
	connessione, err := Obbligatoria(variabile)
	if err != nil {
		return nil, err
	}
	//funzione che mi connette al db
	db, err := database.Collega(ctx, connessione)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", variabile, err)
	}
	log.Printf("collegamento a PostgreSQL riuscito (%s)", variabile)
	return db, nil
}

//funzione che crea le connessioni ai db spedizioni di ogni sede 
// e restituisce la lista dei pool e una lista con il codice di quelli verificati
func GruppiSpedizioni(ctx context.Context, variabile string) (pool map[int]*pgxpool.Pool, verificati []int, err error) {
	nomi := map[int]string{0: variabile}
	//itero sulle env variable 
	for _, voce := range os.Environ() {
		//restiruisce la vriabile prima e dopo l'=
		nome, valore, _ := strings.Cut(voce, "=")
		//verifico se la variabile env è giusta 
		resto, ok := strings.CutPrefix(nome, variabile+"_")
		if !ok || strings.TrimSpace(valore) == "" {
			continue
		}
		codice, err := strconv.Atoi(resto)
		if err != nil || codice < 1 || codice > database.MassimoGruppo || strconv.Itoa(codice) != resto {
			return nil, nil, fmt.Errorf("%s: il gruppo dopo %s_ deve essere un numero tra 1 e %d", nome, variabile, database.MassimoGruppo)
		}
		nomi[codice] = nome
	}

	//creo una mappa di pool e creo una funzione per chiuderli 
	pool = map[int]*pgxpool.Pool{}
	chiudi := func() {
		for _, p := range pool {
			p.Close()
		}
	}

	for codice, nome := range nomi {
		var db *pgxpool.Pool
		if codice == 0 {
			db, err = Database(ctx, nome)
		} else {
			db, err = database.Prepara(ctx, Valore(nome, ""))
		}
		if err != nil {
			chiudi()
			return nil, nil, fmt.Errorf("%s: %w", nome, err)
		}
		pool[codice] = db
		controllo, annulla := context.WithTimeout(ctx, 5*time.Second)
		err = database.VerificaGruppo(controllo, db, codice)
		annulla()
		switch {
		case err == nil:
			verificati = append(verificati, codice)
		case codice != 0 && !errors.Is(err, database.ErrGruppoSbagliato):
			log.Printf("ATTENZIONE: %s non risponde (%v): le sedi del gruppo %d avranno 503 finché non torna", nome, err, codice)
		default:
			chiudi()
			return nil, nil, fmt.Errorf("%s: %w", nome, err)
		}
	}
	if len(pool) > 1 {
		log.Printf("database delle spedizioni: %d gruppi (%d già controllati)", len(pool), len(verificati))
	}
	return pool, verificati, nil
}

// Servi avvia il server HTTP e lo spegne in ordine quando ctx si chiude.
func Servi(ctx context.Context, nome string, handler http.Handler) error {
	// predefinito 0.0.0.0:8080 (tutte le interfacce): è quello che serve in un container
	indirizzo := Valore("LISTEN_ADDR", Valore("HTTP_ADDR", "0.0.0.0:8080"))
	srv := &http.Server{
		Addr:              indirizzo,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errServer := make(chan error, 1)
	go func() {
		log.Printf("servizio %s avviato su %s", nome, indirizzo)
		errServer <- srv.ListenAndServe()
	}()
	select {
	case err := <-errServer:
		return err
	case <-ctx.Done():
		log.Println("arresto in corso")
		spegni, annulla := context.WithTimeout(context.Background(), 10*time.Second)
		defer annulla()
		return srv.Shutdown(spegni)
	}
}
//funzione che imposta la struct del token 
func firmatarioToken() (*autenticazione.Firmatario, error) {
	

	//imposta la durata del token 
	durata, err := time.ParseDuration(Valore("DURATA_TOKEN", "15m"))
	if err != nil || durata < time.Minute {
		return nil, errors.New("DURATA_TOKEN deve essere una durata di almeno un minuto, es. 15m")
	}
	//imposta il jwt secret nel token 
	// deve essere lo stesso nei due servizi (utenti firma i token, tutti e due li verificano),
	// quindi va sempre impostato, anche nel DEV (config/dev/dev.env)
	segreto := []byte(os.Getenv("JWT_SEGRETO"))
	switch {
	case len(segreto) == 0:
		return nil, errors.New("JWT_SEGRETO non impostata: serve ai due servizi per firmare e verificare i token (la stessa per tutti e due)")
	case len(segreto) < 32:
		return nil, errors.New("JWT_SEGRETO deve essere lunga almeno 32 caratteri")
	}
	//imposta una durata per la sessione 
	sessione, err := time.ParseDuration(Valore("DURATA_SESSIONE", "12h"))
	if err != nil || sessione < durata {
		return nil, errors.New("DURATA_SESSIONE deve essere una durata non minore di DURATA_TOKEN, es. 12h")
	}
	//imposta la struct del token 
	return autenticazione.NuovoFirmatario(segreto, durata, sessione), nil
}

// restituisce la chiave interna ovvero la password messa negli header delle richieste http 
// in modo tale che i microservizi possano autenticarsi tra loro 
func chiaveInterna() (string, error) {
	chiave := os.Getenv("CHIAVE_INTERNA")
	switch {
	case chiave == "":
		return "", errors.New("CHIAVE_INTERNA non impostata: serve ai due servizi per chiamarsi (la stessa per tutti e due)")
	case len(chiave) < 32:
		return "", errors.New("CHIAVE_INTERNA deve essere lunga almeno 32 caratteri")
	}
	return chiave, nil
}
//funzione che settta il server di posta 
func servizioEmail(sviluppo bool) autenticazione.ServizioEmail {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		if sviluppo {
			log.Println("ATTENZIONE: SMTP_HOST non impostata, le mail (con password e link di recupero) vengono scritte nel log: solo sviluppo")
		} else {
			log.Println("ATTENZIONE: SMTP_HOST non impostata, le mail non partono (e non finiscono nel log)")
		}
		return autenticazione.ServizioEmailLog{MostraTesto: sviluppo}
	}
	return autenticazione.ServizioEmailSMTP{
		Host:     host,
		Porta:    Valore("SMTP_PORT", "587"),
		Utente:   os.Getenv("SMTP_UTENTE"),
		Password: os.Getenv("SMTP_PASSWORD"),
		Mittente: Valore("SMTP_MITTENTE", "noreply@veloce24.test"),
	}
}
