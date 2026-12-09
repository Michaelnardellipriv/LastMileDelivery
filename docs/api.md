# API — LastMileDelivery

|  |  |
| :---- | :---- |
| **Progetto** | LastMileDelivery — gestione delle spedizioni dell'ultimo miglio per Veloce24 |
| **Team** | GLS |
| **Data** | 03/12/2026 |
| **Versione** | v0.47 — login, creazione, dettaglio e cambio di stato delle spedizioni (allineata a `backend/api/openapi.yaml` 0.47.0) |

 

## Convenzioni generali

Tutte le richieste e le risposte sono JSON (`Content-Type: application/json`, altrimenti `415`) e i campi non previsti nel corpo danno `400`. Il base path è `/api`, in sviluppo su `http://localhost:8080`. Dopo il login ogni richiesta porta `Authorization: Bearer <token>`: senza un token valido la risposta è `401`, con un ruolo che non può fare l'operazione `403`. Gli errori hanno sempre la forma `{ "errore": "descrizione leggibile", "dettagli": [ { "campo": "...", "messaggio": "..." } ] }` (`dettagli` solo per gli errori sui campi) insieme allo status code corretto, mai un `200 OK` con l'esito scritto nel corpo. Date e orari in ISO 8601 con fuso orario; le risposte sono in UTC. Se il database non risponde: `503` con `Retry-After`.

Il contratto completo, con tutti gli altri endpoint, è in `backend/api/openapi.yaml`.

## Endpoint

### `POST /api/auth/login`

Login con email e password, per tutti i ruoli: restituisce il token da mandare nelle richieste successive.

**Corpo della richiesta**

```json
{ "email": "operatore@veloce24.test", "password": "LaMiaPassword1" }
```

`email` e `password` sono obbligatorie; l'email non distingue maiuscole e minuscole.

 

**Risposte**

| Status | Quando | Corpo (esempio) |
| :---- | :---- | :---- |
| `200 OK` | credenziali giuste | `{ "token": "eyJhbGciOiJIUzI1NiIs...", "tipo": "Bearer", "scade_il": "2026-12-03T09:15:00Z", "durata_secondi": 900, "utente": { "id_utente": 10, "ruolo": "operatore", "id": 1, "id_sede": 1, "nome": "Oscar", "cognome": "Rossi", "email": "operatore@veloce24.test" } }` |
| `400 Bad Request` | `email` o `password` mancanti | `{ "errore": "dati non validi", "dettagli": [ { "campo": "password", "messaggio": "obbligatoria" } ] }` |
| `401 Unauthorized` | email sconosciuta o password sbagliata (stessa risposta, per non rivelare quali email esistono) | `{ "errore": "email o password non corrette" }` |
| `403 Forbidden` | password giusta, ma utente disattivato dall'amministratore oppure cliente che non è destinatario di nessuna spedizione | `{ "errore": "account disattivato: contattare l'amministratore" }` |

 

### `POST /api/spedizioni`

L'operatore logistico crea una spedizione nella sua sede: nasce `creata`, oppure già `assegnata` se indica un corriere.

**Corpo della richiesta**

```json
{
  "cod_ordine": "ORD-2026-0001",
  "id_cliente_mittente": 1,
  "id_cliente_destinatario": 2,
  "id_indirizzo_ritiro": 1,
  "id_indirizzo_spedizione": 2,
  "dataora_richiesta_spedizione": "2026-12-03T09:00:00+01:00"
}
```

Tutti i campi sono obbligatori. `cod_ordine` ha da 1 a 50 caratteri (lettere, cifre e `. _ / -`) ed è unico; ritiro e consegna devono essere indirizzi diversi, e della città della sede; la data della richiesta non è nel futuro. Facoltativo `id_corriere`, se messo deve essere un corriere della stessa sede: la spedizione nasce già assegnata a lui.

 

**Risposte**

| Status | Quando | Corpo (esempio) |
| :---- | :---- | :---- |
| `201 Created` | dati validi | `{ "id": 42, "id_sede": 1, "cod_ordine": "ORD-2026-0001", "stato": "creata", "is_reso": false, "creata_il": "2026-12-03T08:05:00Z", "dataora_richiesta_spedizione": "2026-12-03T08:00:00Z", "ritirata_il": null, "id_cliente_mittente": 1, "id_cliente_destinatario": 2, "id_indirizzo_ritiro": 1, "id_indirizzo_spedizione": 2, "id_corriere": null, "annullata_il": null, "tentativi_ritiro_falliti": 0, "tentativi_consegna_falliti": 0 }` |
| `400 Bad Request` | campo mancante, non previsto o non valido; cliente o indirizzo inesistente; indirizzi uguali o fuori dalla città della sede | `{ "errore": "dati non validi", "dettagli": [ { "campo": "id_cliente_destinatario", "messaggio": "obbligatorio" } ] }` |
| `401 Unauthorized` | token mancante o non valido | `{ "errore": "utente non identificato: fare il login e usare Authorization: Bearer <token>" }` |
| `403 Forbidden` | chi chiama non è un operatore logistico | `{ "errore": "solo un operatore logistico può creare una spedizione" }` |
| `409 Conflict` | `cod_ordine` già usato; corriere di un'altra sede o disattivato; destinatario o sede disattivati | `{ "errore": "esiste già una spedizione con questo codice ordine", "dettagli": [ { "campo": "cod_ordine", "messaggio": "già usato" } ] }` |

 

### `GET /api/spedizioni/{id}`

Dettaglio di una spedizione, per chi può vederla: l'operatore della sua sede e l'amministratore vedono tutto; il corriere solo le spedizioni aperte assegnate a lui; il cliente solo quelle di cui è destinatario, senza il corriere e, delle note, solo il motivo di quelle pubbliche.

**Parametri**

| Nome | In | Tipo | Obbligatorio | Descrizione |
| :---- | :---- | :---- | :---- | :---- |
| `id` | path | intero | sì | identificativo della spedizione |

 

**Risposte**

| Status | Quando | Corpo (esempio) |
| :---- | :---- | :---- |
| `200 OK` | la spedizione esiste e chi chiama può vederla | `{ "id": 42, "cod_ordine": "ORD-2026-0001", "stato": "ritirata", "is_reso": false, "indirizzo_ritiro": { "via": "Via Roma", "civico": "10" }, "indirizzo_spedizione": { "via": "Corso Italia", "civico": "5B" }, "id_corriere": 1, "conclusa_il": null, "annullata_il": null, "tentativi_ritiro_falliti": 1, "tentativi_consegna_falliti": 0, "note": [ { "id": 7, "nota": "Magazzino del mittente chiuso", "is_interna": false, "motivo": "mittente assente", "autore": { "ruolo": "corriere", "id": 1 } } ] }` |
| `400 Bad Request` | `id` non è un numero intero positivo | `{ "errore": "id non valido: deve essere un numero intero positivo" }` |
| `401 Unauthorized` | token mancante o non valido | `{ "errore": "utente non identificato: fare il login e usare Authorization: Bearer <token>" }` |
| `404 Not Found` | nessuna spedizione con questo id, oppure chi chiama non può vederla (come se non esistesse) | `{ "errore": "spedizione non trovata" }` |

 

### `PATCH /api/spedizioni/{id}/stato`

Cambia lo stato di una spedizione: il corriere assegnato la porta in `ritirata`, `in consegna` e `consegnata`; l'operatore la annulla, la segna persa o la riporta in `ritirata` dopo una consegna fallita.

**Parametri**

| Nome | In | Tipo | Obbligatorio | Descrizione |
| :---- | :---- | :---- | :---- | :---- |
| `id` | path | intero | sì | identificativo della spedizione |

 

**Corpo della richiesta**

```json
{ "stato": "ritirata" }
```

```json
{ "stato": "annullata", "motivo": "richiesta del mittente", "nota": "Il negozio ha chiamato alle 10" }
```

`annullata` e `persa` richiedono `motivo` (uno dei motivi attivi, pubblico) e `nota` (interna); gli altri stati non li accettano. `assegnata` e `non consegnata` si ottengono con altri endpoint, `creata` mai.

 

**Risposte**

| Status | Quando | Corpo (esempio) |
| :---- | :---- | :---- |
| `200 OK` | passaggio ammesso, oppure la spedizione è già in quello stato (niente cambia) | la spedizione aggiornata, come nel `201` di `POST /api/spedizioni`: `{ "id": 42, "stato": "ritirata", "ritirata_il": "2026-12-03T10:00:00Z", "id_corriere": 1, ... }` |
| `400 Bad Request` | stato mancante o che non si imposta qui; `motivo` o `nota` mancanti per `annullata` e `persa`, o presenti con altri stati; motivo fuori elenco | `{ "errore": "dati non validi", "dettagli": [ { "campo": "motivo", "messaggio": "valore non previsto: usare uno dei motivi di GET /api/motivi" } ] }` |
| `401 Unauthorized` | token mancante o non valido | `{ "errore": "utente non identificato: fare il login e usare Authorization: Bearer <token>" }` |
| `403 Forbidden` | il ruolo non può fare quel passaggio, o la spedizione non è assegnata al corriere che chiama | `{ "errore": "la spedizione non è assegnata a te" }` |
| `404 Not Found` | spedizione inesistente o non visibile a chi chiama | `{ "errore": "spedizione non trovata" }` |
| `409 Conflict` | passaggio non ammesso dallo stato attuale | `{ "errore": "da \"assegnata\" non si può passare a \"consegnata\"" }` |

 

## Test collegati

Per ogni endpoint: due test unitari sul caso riuscito, uno su un caso negativo e un test di integrazione. Gli unitari girano con `go test ./...` in `backend/`; quelli di integrazione con `go test -tags=integration ./tests` sul sistema avviato (variabili `TEST_*` nel README). Test e2e (interfaccia → servizi → database) non ce ne sono.

> `POST /api/auth/login` → `backend/internal/autenticazione/servizio_test.go::TestLoginOperatore`, `::TestLoginClienteDestinatario`, `::TestLoginPasswordSbagliata` (negativo); integrazione `backend/tests/autenticazione_endpoint_test.go::TestLogin`  
>   
> `POST /api/spedizioni` → `backend/internal/spedizioni/servizio_test.go::TestCreaNellaSedeDellOperatore`, `::TestCreaGiaAssegnata`, `::TestCreaDatiNonValidi` (negativo); integrazione `backend/tests/spedizioni_endpoint_test.go::TestCreaSpedizione`  
>   
> `GET /api/spedizioni/{id}` → `backend/internal/spedizioni/servizio_test.go::TestDettaglioOperatoreVedeTutto`, `::TestDettaglioClienteVedeSoloIlMotivo`, `::TestDettaglioNonTrovata` (negativo); integrazione `backend/tests/dettaglio_endpoint_test.go::TestDettaglioSpedizione`  
>   
> `PATCH /api/spedizioni/{id}/stato` → `backend/internal/spedizioni/servizio_test.go::TestCambioStatoCorriereRitira`, `::TestCambioStatoOperatoreAnnulla`, `::TestCambioStatoNonAmmesso` (negativo); integrazione `backend/tests/spedizioni_endpoint_test.go::TestCambioStato`

Restano anche i test trasversali, che valgono per tutti gli endpoint: CORS, Idempotency-Key, token e sessioni, health, gruppi di database (`backend/internal/...`, `backend/tests/gruppi_endpoint_test.go`), Row-Level Security, idempotenza nel database e privilegi del backend (`backend/tests/trasversali_test.go`, `backend/tests/sicurezza_endpoint_test.go`), e i test dell'app Flutter (`flutter_app/test/`).  
