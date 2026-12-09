// Microservizio spedizioni: database delle spedizioni (spedizioni, note, storico,
// impostazioni delle sedi, motivi, posizione dei corrieri).
//
// Variabili: DATABASE_URL (database delle spedizioni), URL_SERVIZIO_UTENTI (es.
// http://utenti-svc:8080), CHIAVE_INTERNA e JWT_SEGRETO (le stesse del servizio utenti),
// più quelle comuni descritte in docs/configuration.md.
package main

import (
	"log"

	"lastmiledelivery/backend/internal/avvio"
	"lastmiledelivery/backend/internal/database"
	"lastmiledelivery/backend/internal/interno"
	"lastmiledelivery/backend/internal/server"
)

func main() {
	if err := esegui(); err != nil {
		log.Fatal("avvio fallito: ", err)
	}
}

func esegui() error {
	//collego al context i segnali del so e di docker 
	ctx, stop := avvio.Contesto()
	defer stop()

	//carico le variabili d'ambiente 
	cfg, err := avvio.Config(ctx)
	if err != nil {
		return err
	}
	//mi ricavo il valore del url del db utenti
	urlUtenti, err := avvio.Obbligatoria("URL_SERVIZIO_UTENTI")
	if err != nil {
		return err
	}
	// ottengo il pool delle connessioni ai db spedizioni di ogni sede 
	pool, verificati, err := avvio.GruppiSpedizioni(ctx, "DATABASE_URL")
	if err != nil {
		return err
	}

	//creo il client per il servizio utenti che sevira al servizio spedizioni
	utenti := interno.NuovoClient("utenti", urlUtenti, cfg.ChiaveInterna, nil)
	//ottengo l'oggetto con il pool verso i vari db e la loro sede associata 
	gruppi, err := database.NuoviGruppi(pool, utenti)
	if err != nil {
		return err
	}
	defer gruppi.Chiudi()
	for _, c := range verificati {
		gruppi.Segna(c)
	}
	//avvio il server http che riceve le chiamate e gli passo l'handler 
	return avvio.Servi(ctx, "spedizioni", server.NuovoSpedizioni(gruppi, cfg, utenti))
}
