# Bug report — 01

| Progetto | Team / cliente | Data | Versione | Autore |
| :---- | :---- | :---- | :---- | :---- |
| LastMileDelivery | GLS / Veloce24 S.r.l. | 07/12/2026 | v0.1 | *Dennis Pasquali* |

*Salvate questo file come `bug-report-<id>.md` (es. `bug-report-01.md`) nella pull request della correzione. `<id>` è un numero o una sigla a vostra scelta: serve solo a distinguere più bug report nello stesso progetto.*

## Sintomo

*Cosa si osserva, dal punto di vista di chi usa l'applicazione — non ancora la causa, solo l'effetto visibile.*

> Dopo UC8 (tentativo di consegna fallito e pacco rimesso in ritirata) il corriere smette di condividere la posizione. Quando rimette il pacco in consegna, l'operatore logistico lo vede subito sulla mappa nel punto in cui era nell'uscita precedente, come se fosse la posizione attuale, anche se il corriere non ha ancora mandato nessuna posizione nuova.

## Passi per riprodurre

*I passi esatti, nell'ordine, che fanno succedere il problema sempre — non "a volte". Se non è riproducibile in modo affidabile, il passo successivo (isolare) non può funzionare.*

> 1. spedizione assegnata al corriere, che la porta in `ritirata` e poi in `in consegna`  
> 2. il corriere invia la posizione (`POST /api/corrieri/posizione`): 201  
> 3. il corriere registra un tentativo di consegna fallito (`POST /api/spedizioni/{id}/tentativi`): 201  
> 4. l'operatore riporta la spedizione in `ritirata` (`PATCH /api/spedizioni/{id}/stato`): 200  
> 5. il corriere rimette la spedizione `in consegna`, senza inviare posizioni  
> 6. l'operatore chiama `GET /api/corrieri/posizioni`: il corriere compare, con la posizione del punto 2

>   
> 

## Causa

*Il punto esatto del codice o della logica che genera il sintomo — non "un bug nel backend", ma la riga, la query o la condizione specifica. Se non sapete indicarla con precisione, il ciclo di debugging non è ancora finito: tornate al passo "isolare" o "ipotesi".*

> La query di `Posizioni` in `backend/internal/posizioni/repository.go` controllava solo che il corriere avesse *adesso* una spedizione `in consegna`, e univa la sua riga di `ultime_posizioni_corrieri` senza guardare quando era stata rilevata. Quella riga non viene cancellata quando il corriere smette di condividere la posizione: alla nuova uscita tornava visibile la posizione della precedente.

## Correzione

*Cosa è stato cambiato nel codice, in una frase, più il nome del test che ora blocca il ritorno di questo bug. Senza il test, questa sezione non è completa: una correzione senza test di regressione può tornare al primo refactoring.*

> La query ora calcola l'inizio del passaggio allo stato in consegna (il passaggio a `in consegna` viene, preso dallo storico) e mostra la posizione solo se è stata rilevata da quel momento in poi (`WHERE p.rilevata_il >= at.inizio_uscita`) \+ test di regressione `TestPosizioneDellUscitaPrecedenteNonVisibile`. Aggiornata anche la descrizione di `GET /api/corrieri/posizioni` in `backend/api/openapi.yaml`.

## Test aggiunto

*Nome/percorso del test e cosa verifica esattamente. Deve fallire se si rimuove la correzione e passare se la si rimette — verificatelo davvero, non a occhio.*

| Test | Percorso | Verifica |
| :---- | :---- | :---- |
| `TestPosizioneDellUscitaPrecedenteNonVisibile` | `backend/tests/integration/tentativo_consegna_test.go` | dopo tentativo fallito, rientro in ritirata e nuova uscita senza posizioni, il corriere non compare tra le posizioni viste dall'operatore. Senza la correzione fallisce (eseguito sul servizio spedizioni non ancora ricostruito), con la correzione passa |

## Verifica di regressione

*Esito dell'esecuzione di tutta la suite dopo la correzione — non solo del test nuovo.*

> Suite completa eseguita il 07/12 dopo aver ricostruito il servizio spedizioni del DEV:  
> 

> - 33/33 unit test Go (`go test ./...` in `backend/`)  
> - 14/14 integration test (`go test -tags=integration ./tests/integration`, con il profilo `gruppo1`), compreso quello nuovo  
> - 74/74 test dell'app (`flutter test`)

>   
> Nessun test che prima passava ora fallisce.  
