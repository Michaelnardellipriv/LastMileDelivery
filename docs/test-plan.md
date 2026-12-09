# Test plan — LastMileDelivery

| Progetto | Team / cliente | Data | Versione |
| :---- | :---- | :---- | :---- |
| LastMileDelivery | GLS / Veloce24 S.r.l. | 07/12/2026 | v0.2 |

*Questo file va salvato come `docs/test-plan.md` nel repository del progetto. Una riga per ogni caso di test: non serve testare tutto, serve testare ciò che decide qualcosa (logica di business, casi limite, ciò che è già stato rotto una volta).*

## Caso d'uso

*Il caso d'uso da cui nasce questa matrice, in una frase — copiato o adattato da `docs/use-cases.md`.*

### UC8 — *corriere tenta di consegnare*

- ### **Attore**:  Operatore logistico

- **Precondizione**: il pacco viene contrassegnato dal corriere come in consegna e non riesce a consegnarlo e segna un tentativo  
- **Risultato osservabile**:   
- Rimette il pacco in ritirato e smette cosi di condividere la propria spedizione

Endpoint: `POST /api/spedizioni/{id}/tentativi` (corriere), `PATCH /api/spedizioni/{id}/stato` (operatore), `GET /api/corrieri/posizioni` (operatore). Contratto in `backend/api/openapi.yaml`.

## Matrice requisito → caso di test → esito

*Ogni riga collega un requisito o un vincolo del caso d'uso a un caso di test concreto. La colonna "Tipo" dichiara il livello (unit / integration / e2e) senza imporre lo strumento. La colonna "Esito" si aggiorna quando il test viene eseguito davvero — non prima.*

| \# | Requisito / vincolo | Caso di test | Input / precondizioni | Risultato atteso | Tipo | Esito |
| :---- | :---- | :---- | :---- | :---- | :---- | :---- |
| 1 | da in consegna si deve poter registrare un tentativo di consegna dove la spedizione puo poi ritornare in ritirata dall’operatore e la posizione del corriere non è più condivisa | happy path — `TestTentativoConsegnaERientro` | spedizione `in consegna` al corriere, che ha inviato la sua posizione | tentativo 201 e stato ancora `in consegna`; l'operatore la rimette in ritirata quindi  200 e stato `ritirata`; il corriere non compare più in `GET /api/corrieri/posizioni`; 1 tentativo nel database | integration | passa  |
| 2 | il corriere registra il tentativo fallito | happy path — `TestTentativoConsegnaRegistrato` | corriere assegnato, `in consegna`, nessun tentativo prima,deve aver inserito motivo e nota | resta `in consegna`, con tentativo di consegna e nota | unit | passa  |
| 3 | l'operatore rimette il pacco in ritirata | happy path — `TestRientroInRitirataDopoIlTentativo` | operatore, `in consegna` con un tentativo fallito | nuovo stato `ritirata` | unit | passa  |
| 4 | i tentativi di consegna hanno un massimo che è (3) | caso limite — `TestTerzoTentativoNonConsegnata` | 2 tentativi già falliti, terzo tentativo | nuovo stato `non consegnata` | unit | passa  |
| 5 | motivo e nota obbligatoriper segnare il tentativo | dati mancanti — `TestTentativoSenzaMotivoENota` | tentativo di consegna senza motivo né nota | 400 | unit | passa  |
| 6 | solo il corriere assegnato registra il tentativo | permesso mancante — `TestTentativoCorriereNonAssegnato` | corriere 2 su una spedizione del corriere 1 | 403 | unit | passa  |
| 7 | si torna in ritirata solo dopo un tentativo fallito | transizione non valida — `TestRientroSenzaTentativo` | operatore, `in consegna` senza tentativi in questa uscita | 409 | unit | passa  |
| 8 | un solo tentativo alla volta prima deve ritornare in ritirata e poi in consegna per registrare un nuovo tentativo | transizione non valida — `TestSecondoTentativoNellaStessaUscita` | secondo tentativo prima dello stato in ritirata | 409 | unit | passa  |

*Aggiungete righe per il vostro dominio: sostituite l'esempio, non limitatevi a copiarlo. Ogni riga negativa (permesso, risorsa inesistente, input sporco) è tanto importante quanto la riga happy path — spesso di più, perché è quella che in produzione capita davvero.*

## Note

*Cosa avete scoperto scrivendo i test che non era chiaro leggendo solo i requisiti (ambiguità, caso non previsto, comportamento da confermare col cliente simulato).*

- non avevamo previsto che un tenativo poteva essere fatto piu volte senza fare in modo che prima la spedizione venisse messa in ritirata e poi in consegna   
- con i test si è inoltre deciso di estendere l’obbligatorietà dei motivi e note a tutti i tentativi invece che soltanto all’ultimo come inizialmente pensato

