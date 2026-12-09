# Uso dell'AI nel progetto

|  |  |
| :---- | :---- |
| **Progetto** | LastMileDelivery |
| **Cliente** | Veloce24 S.r.l. |
| **Team** | GLS — Dennis Pasquali, Francesco Plateroti, Michael Nardelli, Gianluca Vivaldi, Mohammed Amine Reddad, Christian Pellegrini |
| **Data** | 07/12/2026 |
| **Versione** | v1 |

*Questo file registra ogni uso significativo dell'AI nel progetto: cosa è stato chiesto, cosa è stato ottenuto, cosa è stato verificato e come, cosa è stato tenuto o corretto e perché. Non è un allegato: è materiale d'esame quanto il codice. Un caso senza verifica descritta non conta come caso — è solo un'affermazione.*

## Come si compila un caso

Copiate il blocco sotto per ogni uso significativo (almeno uno riuscito e almeno uno da correggere sono obbligatori). "Significativo" vuol dire: ha prodotto codice, test o una decisione che è finita nel progetto — non ogni singola domanda fatta all'AI.

```
### Caso N — <titolo breve>

- **Dove**: <file/funzionalità del progetto interessata>
- **Chiesto**: <il prompt esatto, o il riassunto fedele se molto lungo>
- **Ottenuto**: <cosa ha risposto l'AI, in breve — codice, spiegazione, test>
- **Verificato**: <cosa avete controllato e come — comando eseguito, chiamata
  con un input specifico, log letto, test scritto per il caso negativo>
- **Esito**: tenuto integralmente / corretto / scartato
- **Perché**: <la ragione della decisione, legata a quello che avete verificato>
```

## Esempio — caso riuscito (riferito a LastMileDelivery)

### Caso 1 — Vincoli di stato nello schema fisico delle spedizioni

- **Dove**: schema fisico PostgreSQL delle spedizioni (il 19/10/2026 era `schema_spedizioni.sql`, oggi è `db/spedizioni/schema.sql`), tabelle `spedizioni`, `note` e `tentativi`.  
- **Chiesto**: "mettimi un vicolo nello schema fisico per fare in modo che se assegno una spedizione e la metto nello stato assegnata devo impostare l'idAssegnazione e da assegnata controlla che ci sia anche l’id del corriere della spedizione, controllare anche che una nota messa in tentativo sia riferita alla stessa spedizione,inoltre l’annullamento va permesso solo fino allo stato di assegnata per la spedizione — imposta questi vincoli nello schema fisico e dammi i punti da cambiare nel data model".  
- **Ottenuto**: tre vincoli.  
  - **Assegnazione da "assegnata" in poi**: il `CHECK` `ck_spedizioni_assegnazione_stato` (`stato IN ('creata', 'annullata') OR id_assegnazione_corrente IS NOT NULL`).  
  - **Nota del tentativo della stessa spedizione**: in `note` un `UNIQUE (id, id_spedizione)`, e in `tentativi` la chiave esterna composta `fk_tentativi_nota_stessa_spedizione` (`(id_nota, id_spedizione)` → `note (id, id_spedizione)`).  
  - **Annullamento solo da "creata" o "assegnata"**: il trigger `trg_spedizioni_controlla_annullamento` (`BEFORE UPDATE OF stato`).   
  - l'elenco dei punti da cambiare in `data-model.md`, senza modificarlo.  
- **Verificato**:  
  - Schema eseguito due volte di fila su un PostgreSQL 16 temporaneo in Docker (`exit 0`), poi 9 casi di prova, tutti con l'esito atteso (vedi il log dei test).  
  - Ci sembrava mancasse un vincolo, e l'abbiamo chiesto: "ti sei dimenticato questo vincolo mi sa Nella spedizione da assegnata in poi serve l'idCorriere". L'AI ha risposto che il corriere non sta in `spedizioni` ma nell'assegnazione, dove `id_corriere` è `NOT NULL`: averla vuol dire avere anche il corriere. L'abbiamo controllato sullo schema (`assegnazioni.id_corriere INTEGER NOT NULL`) e nei casi 1 e 4 della prova, rifiutati entrambi dal `CHECK`.  
  - L'AI ha proposto anche di aggiungere `id_corriere` in `spedizioni`, legato all'assegnazione con una chiave esterna composta, ma sconsigliandolo perché è un dato doppio. Non l'abbiamo aggiunto.  
- **Esito**: tenuto integralmente.  
- **Perché**:  
  - Ogni vincolo richiesto ha almeno un caso che deve passare e uno che deve essere rifiutato, e tutti hanno dato l'esito atteso.  
  - Il dubbio sul corriere si è chiarito sullo schema, senza aggiungere colonne doppie.  
  - Nel repository di oggi c'è ancora la chiave esterna sulla nota (`db/spedizioni/schema.sql`, `fk_tentativi_nota_stessa_spedizione`). Il `CHECK` sull'assegnazione e il trigger di annullamento sono stati tolti il 26/11/2026, quando lo schema è stato diviso per sede (commit `af40e11`).

## Esempio — caso da correggere (riferito a LastMileDelivery)

### Caso 2 — Endpoint di cambio stato, prima versione: stati non del database

- Dove: backend Go, `PATCH /api/spedizioni/{id}` (`types/stato_type.go`, `spedizioni_service.go`, `spedizioni_repository.go`, `spedizioni_handler.go`), e l'`ENUM` `stato_spedizione` in `db/schema_LastMileDb.sql`.  
- **Chiesto** (27/10/2026): "basandoti sui documenti che ci sono definisci l'endpoint per gestire il cambio di stato delle spedizioni, avevo provato a fare qualcosa nel backend ma correggimelo e lasciami i due endpoint 1 per creare la spedizione l'altro per cambiare stato della spedizione e segui tutte le best practice che ti ho elencato".  
- **Ottenuto**:  
  - Due endpoint (POST /api/spedizioni e PATCH /api/spedizioni/{id}), divisi in handler, service e repository.  
  - Idempotency-Key sul POST, e una transazione con blocco della riga.  
  - Test unitari, test HTTP e 19 test delle API, tutti verdi.  
  - Però l'AI aveva **cambiato l'ENUM del database** per le email del cliente mittente: persa → smarrita, non consegnata → consegna non riuscita, e infatti ha aggiunto un nuovo stato da restituire al mittente che non era richiesto.  
  - In più aveva messo un flusso suo: al terzo tentativo di consegna fallito la spedizione passava da sola in da restituire al mittente, e da consegna non riuscita l'operatore la poteva riportare in assegnata.  
- **Verificato**:  
  - Leggendo il riepilogo dell'AI. Nella parte "Altre modifiche — Schema" c'era scritto che gli stati ora erano quelli del cliente e che il database andava ricreato: lo schema era stato toccato senza che lo chiedessimo.  
  - Confrontando la sua tabella delle transizioni con il nostro flusso: non coincidevano.  
  - I test non potevano accorgersene, perché erano scritti dall’AI stessa ed erano progettati per funzionare con quello stato in piu  
- **Esito**: tenuto parzialmente.   
  - Con un secondo prompt, che diceva quali stati usare e descriveva il flusso passo per passo: "togli gli eventuali stati che hai aggiunto devono essere solo quelli che c'erano nel db e il workflow è il seguente \[…\]".  
  - Ora il backend usa solo gli 8 stati del database (`creata`, `assegnata`, `ritirata`, `persa`, `in consegna`, `consegnata`, `non consegnata`, `annullata`), e lo schema è tornato com'era nel commit.  
  - Test unitari e di integrazione rieseguiti su un PostgreSQL in Docker: passano anche alla seconda esecuzione. Coprono 3 ritiri falliti, 3 consegne fallite e la riassegnazione prima e dopo il ritiro.  
  - Le risposte reali rispettano `openapi.yaml`.  
  - Oggi in `db/spedizioni/schema.sql` l'`ENUM` ha ancora gli 8 stati originali; "smarrita in deposito" e "smarrita durante il trasporto" sono solo motivi, non stati.  
- **Perché**:  
  - una base degli endpoint c’era cosi come della logica bastava soltanto scartare il nuovo stato e rimodificare un po la logica.  
    .

## Log dei test generati

test generati dall’ai per le due funzionalita 

| Test | Tipo | Verificato come | Esito | Perché |
| :---- | :---- | :---- | :---- | :---- |
| Caso 1 · spedizione `assegnata` senza assegnazione | negativo | eseguito: `violates check constraint "ck_spedizioni_assegnazione_stato"` | tenuto | prova che non si può assegnare senza assegnazione, quindi senza corriere |
| Caso 1 · spedizione `assegnata` con assegnazione | happy path | eseguito: nessun errore | tenuto | il caso normale non deve essere bloccato dal vincolo |
| Caso 1 · spedizione `ritirata` con assegnazione | happy path | eseguito: nessun errore | tenuto | il vincolo vale anche per gli stati dopo `assegnata` |
| Caso 1 · tolgo l'assegnazione a una `ritirata` | negativo | eseguito: `violates check constraint "ck_spedizioni_assegnazione_stato"` | tenuto | copre il caso inverso: perdere il corriere dopo il ritiro |
| Caso 1 · annullo una `ritirata` | negativo | eseguito: `La spedizione 1 non può essere annullata: è nello stato "ritirata"` | tenuto | prova il trigger, che un `CHECK` non poteva fare |
| Caso 1 · annullo una `creata` | happy path | eseguito: nessun errore; nel riepilogo la spedizione 2 è `annullata` | tenuto | l'annullamento ammesso deve passare |
| Caso 1 · annullo una `assegnata` | happy path | eseguito: nessun errore; nel riepilogo la spedizione 3 è `annullata` | tenuto | è l'ultimo stato da cui si può annullare |
| Caso 1 · tentativo con nota della stessa spedizione | happy path | eseguito: nessun errore; nel riepilogo c'è il tentativo 1 sulla spedizione 1 con la nota 1 | tenuto | la chiave esterna composta non blocca il caso giusto |
| Caso 1 · tentativo con nota di un'altra spedizione | negativo | eseguito: `violates foreign key constraint "fk_tentativi_nota_stessa_spedizione"` | tenuto | senza questo test non si vedrebbe se la chiave composta funziona |
| Caso 2 · `TestTransizioni`, 12 passaggi ammessi (assegna, riassegna prima e dopo il ritiro, annulla da creata e da assegnata, persa dopo il ritiro e in consegna, ritiro non riuscito, ritira, in consegna, consegna, consegna non riuscita che torna in `ritirata`) | happy path | eseguito con `go test ./...` il 27/10: `ok`; ogni riga confrontata con il flusso scritto nel secondo prompt | tenuto | ogni riga è un passaggio del nostro flusso, con il ruolo giusto |
| Caso 2 · `TestTransizioni`, 7 transizioni non ammesse (salta stati, `non consegnata` al primo tentativo, annulla dopo il ritiro, persa prima del ritiro, cambi da stati finali) | negativo | eseguito con `go test ./...` il 27/10: `ok`; ognuna deve dare `ErrTransizione` | tenuto | senza questi casi un salto di stato passerebbe inosservato |
| Caso 2 · `TestTransizioni`, 6 casi di ruolo (corriere che assegna, annulla o segna persa; operatore che ritira o consegna; corriere non assegnato) | negativo | eseguito con `go test ./...` il 27/10: `ok`; ognuno deve dare `ErrNonAutorizzato` | tenuto | fissano chi può fare ogni passaggio, che era uno dei punti corretti |
| Caso 2 · `TestTransizioni`, 8 casi di dati mancanti (assegna senza corriere, consegna fallita senza nota o motivo, persa senza nota, motivo o corriere dove non servono) | negativo | eseguito con `go test ./...` il 27/10: `ok`; ognuno deve dare `ErrValidazione` | tenuto | le note e i motivi obbligatori sono regole del cliente |
| Caso 2 · `TestTentativiDiRitiro` | edge case | eseguito con `go test ./...` il 27/10: `ok`; 3 ritiri falliti accettati, il 4° e il passaggio a `ritirata` rifiutati, poi l'operatore annulla | tenuto | è il limite dei 3 ritiri; il controllo su `ritirata` è stato aggiunto dopo la tua precisazione sui ritiri |
| Caso 2 · `TestTentativiDiConsegna` | edge case | eseguito con `go test ./...` il 27/10: `ok`; ai tentativi 1 e 2 si torna in `ritirata` e `non consegnata` è rifiutata, al 3° il contrario, con nota e motivo | tenuto | è il confine tra tentativo intermedio e ultimo tentativo |
| Caso 2 · `TestRiassegnazione` | happy path | eseguito con `go test ./...` il 27/10: `ok`; letto: usa gli stessi input di due casi di `TestTransizioni` ("riassegna prima del ritiro" e "riassegna dopo il ritiro") | scartato | è un doppione; il controllo in più, il nuovo corriere, lo fa già il test di integrazione `riassegnazione_prima_e_dopo_il_ritiro` sulla risposta vera |
| Caso 2 · `TestRipetereLaStessaRichiestaNonCambiaNiente` | edge case | eseguito con `go test ./...` il 27/10: `ok`; ripetere `ritirata`, la stessa riassegnazione o `annullata` non cambia niente, ma un altro corriere riceve `ErrNonAutorizzato` | tenuto | un nuovo invio dopo un timeout non deve fare danni |
| Caso 2 · `TestAnnullamentoEOperazioniSalvate` | happy path (generato ma superficiale) | eseguito con `go test ./...` il 27/10: `ok`; letto: chiama solo `decidi()` su un servizio creato con il repository `nil` (`NuovoServizioSpedizioni(nil, 3)`) | scartato | il nome promette che l'annullamento venga salvato, ma senza repository non si salva niente; il salvataggio lo controlla `annullamento_solo_prima_del_ritiro` nello storico |
| Caso 2 · `TestValidaCambio` | negativo | eseguito con `go test ./...` il 27/10: `ok`; `smarrita` come stato sconosciuto, nota di soli spazi, motivo fuori elenco e corriere 0 devono dare `ErrValidazione` | tenuto | il caso `smarrita` conferma che gli stati inventati non passano più |
| Caso 2 · `ciclo_completo_fino_a_consegnata` | happy path | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; 5 righe di storico, 3 con il corriere, poi `409` su una spedizione consegnata | tenuto | è il percorso normale fino alla fine, con lo storico scritto dai trigger |
| Caso 2 · `ripetere_la_richiesta_non_cambia_niente` | edge case | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; dopo la seconda `ritirata` lo storico ha lo stesso numero di righe | tenuto | il test unitario guarda la decisione, questo guarda il database |
| Caso 2 · `riassegnazione_prima_e_dopo_il_ritiro` | happy path | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; la risposta ha il nuovo corriere, il vecchio riceve `403`, riassegnare in consegna dà `409` | tenuto | è la regola del secondo prompt: la riassegnazione non cambia lo stato |
| Caso 2 · `tre_ritiri_falliti_poi_annullata_dall_operatore` | edge case | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; nel database 3 tentativi con la nota interna del corriere, il 4° e `ritirata` danno `409`, il corriere che annulla `403`, l'operatore `200` | tenuto | prova il limite dei ritiri e chi chiude la spedizione |
| Caso 2 · `tentativi_di_consegna_fino_a_non_consegnata` | edge case | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; 3 tentativi nel database con nota interna e motivo, `non consegnata` solo al 3° | tenuto | prova lo stesso confine del test unitario, ma sui dati salvati |
| Caso 2 · `consegna_non_riuscita_richiede_nota_e_motivo_400` | negativo | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; senza nota e motivo arriva `400` con i due campi, un motivo fuori elenco ("pioveva") dà `400` | tenuto | controlla anche che l'errore dica quali campi correggere |
| Caso 2 · `ritiro_fallito_ripetuto_con_idempotency_key` | edge case | la prima esecuzione è fallita con `atteso 201, ottenuto 409`: il test usava il codice ordine `IDEM`, già usato da un altro test; rinominato `IDEMRIT`, poi `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; la seconda risposta ha `Idempotent-Replayed: true` e c'è un solo tentativo | tenuto (corretto) | l'errore era nel test, non nel codice: l'ha mostrato il messaggio del `409` |
| Caso 2 · `annullamento_solo_prima_del_ritiro` | happy path | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; c'è `annullata_il`, nello storico c'è la riga di annullamento con l'operatore, dopo il ritiro arriva `409` | tenuto | è l'unico test che verifica che l'annullamento sia salvato davvero |
| Caso 2 · `persa_solo_operatore_con_nota` | negativo | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; prima del ritiro `409`, il corriere `403`, l'operatore senza nota `400`, con nota `200`, poi la spedizione non si muove più (`409`) | tenuto | usa lo stato del database `persa` al posto di `smarrita` |
| Caso 2 · `transizioni_non_ammesse_409` | negativo | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; `consegnata` da `creata` e da `assegnata` danno `409` | tenuto | lo stesso controllo dei casi unitari, ma verifica che via HTTP diventi `409` |
| Caso 2 · `errori_sui_dati_400` | negativo | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; stato "volata", corpo vuoto, assegnazione senza corriere e corriere inesistente danno `400`, l'ultimo con il campo `id_corriere` | tenuto | copre l'input sbagliato che arriva dal client |
| Caso 2 · `spedizione_inesistente_404_e_id_non_valido_400` | negativo | eseguito con `go test -tags=integration ./tests` contro il server e un PostgreSQL in Docker, due volte di fila: `ok`; id 999999999 dà `404`, id "abc" dà `400` | tenuto | distingue risorsa inesistente da richiesta malformata |
| Caso 2 · prima versione, `TestTransizioni` con stati non del database ("smarrita in consegna", "consegna non riuscita", "ripianifica dopo mancata consegna", "restituire a mano", "corriere segna smarrita", "non riuscita senza nota", "non riuscita senza motivo", "smarrita senza nota") | vari | passavano (`--- PASS: TestTransizioni`), ma letti: usano `smarrita`, `consegna non riuscita` e `da restituire al mittente`, che non sono nell'`ENUM` del database | scartato | provavano il flusso inventato del caso 2: passavano perché erano scritti sullo stesso codice sbagliato |
| Caso 2 · prima versione, `TestTransizioni` caso "torna indietro" (da `in consegna` a `ritirata` \= errore) | negativo | passava, ma letto contro il nostro flusso: da `in consegna` a `ritirata` è proprio il modo in cui il corriere registra una consegna fallita | scartato | era sbagliato al contrario; ora c'è "consegna non riuscita torna in ritirata" tra i passaggi ammessi |
| Caso 2 · prima versione, `TestUltimoTentativoChiudeLaSpedizione` | edge case | passava; letto: al 3° tentativo si aspetta che la spedizione vada da sola in `da restituire al mittente` | scartato | nel nostro flusso al 3° tentativo è il corriere a mettere `non consegnata`; sostituito da `TestTentativiDiConsegna` |
| Caso 2 · prima versione, `TestRipianificazioneMantieneIlCorriere` | happy path | passava; letto: parte da `consegna non riuscita` e l'operatore la riporta in `assegnata` | scartato | lo stato di partenza non esiste nel database e il passaggio non è nel nostro flusso |
| Caso 2 · prima versione, `tre_consegne_non_riuscite_da_restituire_al_mittente` (integrazione) | edge case | passava contro il server; letto: si aspetta `da restituire al mittente` al 3° tentativo e la ripianificazione dell'operatore | scartato | sostituito da `tentativi_di_consegna_fino_a_non_consegnata` |
| Caso 2 · prima versione, `smarrita_solo_operatore` (integrazione) | negativo | passava; letto: usa lo stato `smarrita` | scartato | sostituito da `persa_solo_operatore_con_nota`, con lo stato del database |
| Caso 2 · prima versione, `riassegnazione_e_corriere_non_assegnato_403` (integrazione) | negativo | passava; letto: copre solo la riassegnazione prima del ritiro | scartato | nel nostro flusso si riassegna anche dopo il ritiro; sostituito da `riassegnazione_prima_e_dopo_il_ritiro`, che prova tutti e due i casi |

I 9 test del caso 1 sono stati eseguiti su un database usa-e-getta, dopo aver lanciato due volte lo schema, e non sono salvati nel repository.

I test del caso 2 sono stati scritti come codice Go ma quelli scartati non ci sono più  
