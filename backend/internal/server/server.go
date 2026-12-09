// Package server mette insieme i due microservizi:
//
//   - utenti (NuovoUtenti, database globale): login, utenti, clienti, sedi (con il loro
//     indirizzo e la geografia), motivi pubblici;
//   - spedizioni (NuovoSpedizioni, database delle spedizioni, uno per gruppo di sedi):
//     spedizioni, indirizzi di ritiro e consegna, note, storico, impostazioni delle sedi,
//     posizione dei corrieri.
//
// Ognuno è un programma a sé (cmd/utenti, cmd/spedizioni) con la sua immagine e il suo
// database. Davanti c'è chi smista i percorsi /api: in Kubernetes l'Ingress
// (k8s/base/ingress.yaml), nel DEV il gateway del docker compose (config/dev/gateway.conf).
package server

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"lastmiledelivery/backend/internal/anagrafiche"
	"lastmiledelivery/backend/internal/autenticazione"
	"lastmiledelivery/backend/internal/configurazione"
	"lastmiledelivery/backend/internal/database"
	"lastmiledelivery/backend/internal/httpx"
	"lastmiledelivery/backend/internal/idempotenza"
	"lastmiledelivery/backend/internal/identita"
	"lastmiledelivery/backend/internal/interno"
	"lastmiledelivery/backend/internal/motivi"
	"lastmiledelivery/backend/internal/posizioni"
	"lastmiledelivery/backend/internal/sessioni"
	"lastmiledelivery/backend/internal/spedizioni"
)

type Config struct {
	Firmatario           *autenticazione.Firmatario
	ServizioEmail        autenticazione.ServizioEmail
	LinkRecuperoPassword string
	AmmettiHeaderID      bool
	CORS                 *httpx.CORS
	// ChiaveInterna protegge le rotte /interno tra i due servizi (CHIAVE_INTERNA).
	ChiaveInterna string
	// Contesto del processo: quando si chiude si ferma la pulizia periodica delle chiavi
	// di idempotenza. Se è nil la pulizia non parte (es. nei test).
	Contesto context.Context
}

// idempotenza: le Idempotency-Key stanno nel database del servizio, quindi valgono per
// tutte le sue repliche.
func idempotente(repo *idempotenza.Repository, cfg Config) httpx.Middleware {
	registro := idempotenza.NuovoRegistro(repo)
	if cfg.Contesto != nil {
		go registro.PuliziaPeriodica(cfg.Contesto)
	}
	return registro.Middleware
}

func conCORS(h http.Handler, cfg Config) http.Handler {
	if cfg.CORS == nil {
		return h
	}
	return cfg.CORS.Middleware(h)
}

// NuovoUtenti è il microservizio con il database globale: fa il login (emette i token)
// e gestisce utenti, clienti, sedi e indirizzi. spedizioni è il client verso l'altro
// servizio (serve per spostare un corriere di sede).
func NuovoUtenti(db *pgxpool.Pool, cfg Config, spedizioni *interno.Client) http.Handler {
	// ogni token vale solo se la sua sessione è aperta nel database globale; chiuderla
	// (logout, disattivazione, cambio di sede, nuova password) lo invalida subito, anche
	// sul servizio spedizioni, a cui le sessioni chiuse si comunicano prima del commit
	utenti := identita.NuovoRepository(db)
	registro := sessioni.Nuovo(db, spedizioni, cfg.Firmatario.DurataSessione())
	richiediUtente := identita.Richiedi(utenti, utenti, cfg.Firmatario, cfg.AmmettiHeaderID)
	idem := idempotente(idempotenza.NuovoRepository(db), cfg)

	rotte := httpx.NuoveRotte()
	registraSalute(rotte, db)

	servizioAutenticazione := autenticazione.NuovoServizio(autenticazione.NuovoRepository(db, registro), registro,
		cfg.Firmatario, cfg.ServizioEmail, cfg.LinkRecuperoPassword)
	autenticazione.NuovoHandler(servizioAutenticazione).Registra(rotte, richiediUtente)

	repo := anagrafiche.NuovoRepository(db, spedizioni, registro)
	anagrafiche.NuovoHandler(anagrafiche.NuovoServizio(repo, cfg.ServizioEmail)).Registra(rotte, richiediUtente, idem)
	anagrafiche.NuovoHandlerInterno(repo).Registra(rotte, interno.Protetto(cfg.ChiaveInterna))

	// motivi pubblici, uguali per tutte le sedi: l'amministratore li gestisce, il servizio
	// spedizioni li legge da /interno/motivi
	repoMotivi := motivi.NuovoRepository(db)
	motivi.NuovoHandler(motivi.NuovoServizio(repoMotivi)).Registra(rotte, richiediUtente, idem)
	motivi.NuovoHandlerInterno(repoMotivi).Registra(rotte, interno.Protetto(cfg.ChiaveInterna))

	return conCORS(rotte.Handler(), cfg)
}

//funzione che ritorna l'handler che gestisce le spedizioni 
//cfg oggetto con le conf delle env per il microservizio
// anagrafe client http per il db degli utenti
func NuovoSpedizioni(gruppi *database.Gruppi, cfg Config, anagrafe *interno.Client) http.Handler {
	//controlla firma e scadenza del token e puoi con controllo revoche vede se il token è stato revocato (dall'amministratore)
	richiediUtente := identita.Richiedi(identita.NuovoControlloRevoche(gruppi), anagrafe, cfg.Firmatario, cfg.AmmettiHeaderID)
	
	idem := idempotente(idempotenza.NuovoRepositoryPerGruppi(gruppi), cfg)
	

	// crea il router vuoto
	rotte := httpx.NuoveRotte()
	// Registra GET /health (risponde sempre "ok") e GET /ready (ping al database principale, 503 se non risponde).
	registraSalute(rotte, gruppi)

	// creo il repository per modificare le impostazioni dell0'amnministratore questo crea anche la entry delle impostazioni nel db globale
	repositoryConfigurazione := configurazione.NuovoRepository(gruppi, anagrafe)
	
	// collega al handler per le config il service e a questo il suo repo e gli collega il controller vuoto + la funzione per l'idempotenza e la verifica dell utente
	configurazione.NuovoHandler(configurazione.NuovoServizio(repositoryConfigurazione)).Registra(rotte, richiediUtente, idem)

	repo := spedizioni.NuovoRepository(gruppi, anagrafe)
	spedizioni.NuovoHandler(spedizioni.NuovoServizio(repo, repositoryConfigurazione)).Registra(rotte, richiediUtente, idem)

	//aggiungo alle spedizioni un nuovo handler inerno per gestire le rotte interne e gli do la chiave privata interna per poterlo usare
	spedizioni.NuovoHandlerInterno(repo).Registra(rotte, interno.Protetto(cfg.ChiaveInterna))

	//collego l'handler delle posizioni dei corrieri
	posizioni.NuovoHandler(posizioni.NuovoServizio(posizioni.NuovoRepository(gruppi, anagrafe))).Registra(rotte, richiediUtente)

	// collego handler per gestione indirizzi di ritiro e consegna 
	spedizioni.NuovoHandlerIndirizzi(spedizioni.NuovoServizioIndirizzi(repo)).Registra(rotte, richiediUtente, idem)

	//per ogni percorso registrato, una risposta di riserva 405 se il metodo è sbagliato (es. DELETE /api/spedizioni/1 → 405 con Allow: GET, PATCH);
	//una risposta 404 per i percorsi che non esistono;
	// un handler esterno che mette gli header di sicurezza su ogni risposta (nosniff, DENY, no-referrer, no-store).
	//il con cors intercetta la chiamata prima dell'handler e verifica se l'origine da cui proviene e giusta seno la scarte
	//ancor prima di darla al gestore delle rotte
	return conCORS(rotte.Handler(), cfg)
}
