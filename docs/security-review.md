# Security review — LastMileDelivery

|  |  |
| :---- | :---- |
| **Progetto / cliente** | LastMileDelivery (Veloce24 S.r.l.) |
| **Team compilatore** | GLS — Dennis Pasquali, Francesco Plateroti, Michael Nardelli, Gianluca Vivaldi, Mohammed Amine Reddad, Christian Pellegrini |
| **Progetto revisionato** | proprio progetto (autorevisione) |
| **Data** | 09/12/2026 |
| **Versione** | 2.0 |

*Compilate questo file due volte per lo stesso team: una come autovalutazione sul vostro progetto, una come review ricevuta dall'altro team. Se usate due file, incollate qui sotto entrambi i risultati con l'intestazione sopra aggiornata per ciascuno.*

## Checklist

Per ogni voce: rispondete **Sì / No / Parziale**, indicate come l'avete verificato (endpoint provato, file letto, comando eseguito) e, se "No" o "Parziale", aprite una riga nella tabella delle criticità.

| \# | Categoria | Domanda verificabile | Risposta | Evidenza |
| :---- | :---- | :---- | :---- | ----- |
| 1 | Autenticazione | Chiamando un endpoint protetto senza token/sessione valida, ottengo un rifiuto (401) e non il dato? | Sì | `GET /api/spedizioni` e `GET /api/utenti` senza header `Authorization` → 401 `utente non identificato`; con `Bearer token non valido` → 401 `token non valido o scaduto`. idem con Token con sessione chiusa |
| 2 | Autorizzazione per ruolo | Chiamando un endpoint con un token valido ma di un ruolo che non dovrebbe poter eseguire l'operazione, ottengo 403 e non l'esecuzione? | Si |  **Endpoint** **Ruolo usato nella prova** **Riservato a** **Risultato** `GET /api/utenti` operatore amministratore 403 `POST /api/utenti` operatore, corriere amministratore 403 `POST /api/sedi` operatore, corriere amministratore 403 `PATCH /api/sedi/1` operatore, corriere amministratore 403  |
| 3 | Validazione input lato server | Inviando all'API, senza passare dal form, un valore fuori dai valori ammessi o di tipo sbagliato, il server rifiuta con 400 e un messaggio specifico? | Sì | Con `curl`, come operatore: `PATCH /api/spedizioni/1/stato` con `"stato":"test"` → 400 `valore non previsto: ammessi creata, assegnata, …`; `POST /api/spedizioni` con un campo inesistente → 400 `campo non previsto: campo_inesistente`; `POST /api/clienti` senza dati → 400 con l'elenco dei campi obbligatori; `POST /api/auth/login` con `"password":123` → 400 `campo password: tipo non valido, atteso stringa`; corpo non JSON → 400 `JSON non valido` |
| 4 | Secret fuori dal codice | Cercando `password`, `key`, `secret`, `token` nel codice e in `git log -p`, non trovo valori reali, solo riferimenti a variabili d'ambiente? | Sì | `git log --all -p` (172 commit) filtrato sulle variabili `*PASSWORD*`, `*SECRET*`, `*KEY*`, `*TOKEN*`, `*CHIAVE*`: solo nomi di variabili, segnaposto e valori non segreti (`DURATA_TOKEN`, `LINK_RECUPERO_PASSWORD`). Gli unici file di credenziali mai versionati, `k8s/secret.yaml` `.env.example`, `config/dev.env.example`, `k8s/esempi/secret-example.yaml`, contengono solo segnaposto (`POSTGRES_PASSWORD: "POSTGRES_PASSWORD"`). `config/dev/dev.env` non è versionato (`.gitignore`); i valori di TEST sono nei Secret del cluster. Nessun file `.pem`/`.key` nella cronologia |
| 5 | Dipendenze | Esiste un lockfile committato e uno strumento di controllo vulnerabilità è stato eseguito, con esito noto, prima di oggi? | Parziale | Lockfile versionati: `backend/go.sum`, `flutter_app/pubspec.lock`. Nessuno strumento di controllo eseguito: `govulncheck` non è installato e non c'è una pipeline che lo esegua (nessun `.github/workflows`) |
| 6 | Logging sicuro | Aprendo i log di un'operazione recente trovo chi/cosa/quando/su cosa, senza password, token o dati personali non necessari? | Sì | `nei log k8s del servizio utenti trovo`: righe come `audit utente=operatore:1 azione=accesso_negato metodo=GET percorso=/api/utenti`, `audit utente=corriere:1 azione=login`. Cercando `@`, `password=`, `token=`, `Bearer`, `eyJ` nei log di utenti e spedizioni delle ultime 24 ore: 0 righe |
| 7 | Tracciabilità delle operazioni | Per un'operazione sensibile (assegnazione, cambio stato, cambio ruolo) esiste una riga di log che permette di ricostruire chi l'ha fatta e quando? | Parziale | Cambio stato sì: `audit utente=corriere:167 azione=spedizione_stato spedizione=710 a=ritirata`e anche operazioni sugli utenti2026/12/07 11:18:48 audit utente=operatore:1 azione=login 2026/12/07 15:22:05 audit utente=operatore:1 azione=logout 2026/12/07 15:22:12 audit utente=- azione=login\_fallito id\_utente=1 motivo=password 2026/12/07 19:36:53 audit utente=amministratore:13 azione=cambio\_ruolo\_rifiutato id\_utente=274 2026/12/07 19:36:54 audit utente=operatore:56 azione=accesso\_rifiutato percorso=/api/clienti motivo=sessione\_chiusa\_o\_scaduta:\_rifare\_il\_login 2026/12/07 19:40:33 audit utente=amministratore:15 azione=sede\_creata sede=57 gruppo\_spedizioni=1 2026/12/07 19:40:48 audit utente=amministratore:15 azione=sessioni\_chiuse id\_utente=304 numero=1 motivo=utente\_disattivato 2026/12/07 19:40:48 audit utente=amministratore:15 azione=utente\_modificato id\_utente=304 ruolo=operatore campi=attivo attivo=false  |

## Criticità trovate

*Una riga per ogni "No" o "Parziale" della checklist. `Corretta` si spunta solo quando la modifica è nel codice, non quando è solo pianificata.*

| ID | Categoria | Descrizione | Dove (file/endpoint) | Corretta | Riferimento (commit/diff) |
| :---- | :---- | :---- | :---- | :---- | :---- |
| C1 | Autorizzazione per ruolo | Il ruolo si controllava **dopo** la lettura e la validazione del corpo: un corriere, un cliente o un amministratore che chiamava `POST /api/spedizioni` con dati sbagliati riceveva 400 con l'elenco dei campi e delle regole (non 403\) comunque l'operazione se aveva i dati validi rispondeva 403, tuttavia il tentativo non finiva nel log di audit (`accesso_negato`); lo stesso per `POST .../tentativi` (con utente non di tipo corriere) e `PATCH .../stato` (con utente cliente, amministratore).  | `POST /api/spedizioni`, `POST /api/spedizioni/{id}/tentativi`, `PATCH /api/spedizioni/{id}/stato` — `backend/internal/spedizioni/handler.go`  | Sì | PR 81 |
| C2 | Hardening (header HTTP) | La pagina del frontend (login compreso) non mandava `X-Frame-Options` né `Content-Security-Policy: frame-ancestors`: un altro sito poteva caricarla in un iframe e far cliccare l'utente a sua insaputa (clickjacking); mancava anche `X-Content-Type-Options: nosniff`. L'API li aveva già (`backend/internal/httpx/rotte.go:47`) | `https://lastmile.test/` — `flutter_app/nginx.conf` (prima: solo `Cache-Control` e `Referrer-Policy`) | Sì | PR 81 |
| C3 | DDOS | limitare i tentativi di login  | \`POST /api/auth/login\` — \`backend/internal/autenticazione/servizio.go\` (\`Login\`, nessun conteggio dei tentativi falliti), \`backend/internal/autenticazione/handler.go:77\`; \`k8s/base/ingress.yaml\` senza \`nginx.ingress.kubernetes.io/limit-rps\`  | No | PR 81 |

## Note per chi legge questa review

*Se questa checklist l'ha compilata un altro team sul vostro progetto: qui scrivete come avete usato le loro segnalazioni — cosa avete corretto subito, cosa avete rimandato e perché, non solo "grazie, fatto".*

