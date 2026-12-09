# Checklist di code review — bug-report-01 (posizione dell'uscita precedente)

| Progetto | Team revisionato | Team revisore | Data | Pull request |
| :---- | :---- | :---- | :---- | :---- |
| LastMileDelivery | *Dennis Pasquali* | *Micheal Nardelli* | 07/12/2026 | *riferimento alla PR, da aprire* |

*Compilate questa checklist guardando il diff della pull request e `bug-report-<id>.md`, non l'intero progetto. Ogni voce ha una risposta sì/no più un riferimento concreto (riga, test, caso della matrice) — un commento senza riferimento è un'opinione, non una revisione.*

## Correttezza

*Fa quello che dice il caso d'uso? Gestisce i casi negativi della matrice di test, non solo l'happy path?*

- [x] Sì — *riferimento:* la condizione `p.rilevata_il >= at.inizio_uscita` (riga 151 di `backend/internal/posizioni/repository.go`) nasconde la posizione di un'uscita finita, come chiede UC8 (riga 11 di `docs/test-plan.md`). Una posizione inviata nell'uscita in corso resta visibile: lo verifica `TestTentativoConsegnaERientro` (riga 1 della matrice).

## Leggibilità

*Un compagno che non l'ha scritta capisce la correzione in due minuti, senza dover chiedere spiegazioni a voce?*

- [x] Sì — *riferimento:* il commento sopra `Posizioni` (righe 125-129 di `repository.go`) spiega cos'è l'uscita in corso e perché una posizione precedente non si mostra.

## Test

*C'è un test nuovo per questa correzione? Fallisce senza la correzione e passa con la correzione? La suite intera passa ancora?*

- [x] Sì — *riferimento:* `TestPosizioneDellUscitaPrecedenteNonVisibile` in `backend/tests/integration/tentativo_consegna_test.go`. Fallisce sul servizio spedizioni senza la correzione e passa dopo averlo ricostruito. La suite intera passa: 33 unit Go, 14 integration, 74 Flutter.

## Impatto

*Cosa tocca la modifica oltre a quello che si vede nel diff? Un ruolo o un caso che prima funzionava potrebbe essersi rotto?*

- [x] Sì (l'impatto è stato verificato) — *riferimento:* cambia solo la lettura (`GET /api/corrieri/posizioni`). L'invio della posizione (`Registra`) non cambia: un corriere senza spedizioni in consegna riceve ancora 409\. La stessa lettura serve alla mappa e al dettaglio della spedizione dell'operatore (`flutter_app/lib/operatore/dettaglio.dart`), dove la posizione vecchia non compare più

## Esito

*Una sola casella, non un mezzo giudizio.*

- [x] Approvata così com'è  
- [ ] Approvata con commenti minori (non bloccanti)  
- [ ] Richieste modifiche — non si può chiudere senza rivederla

## Commenti

*Elenco dei commenti lasciati, ognuno con riga/test/caso citato. Niente valutazioni sulla persona: si commenta il codice.*

>   
