# Attori e casi d'uso — LastMileDelivery/ Veloce24

|  |  |
| :---- | :---- |
| **Team** | *(GLS, componenti)* |
| **Cliente** | *(Veloce24 S.r.l.)* |
| **Data** | 23/09/2026 |
| **Versione** | v2 |

## Attori

*Un attore è un ruolo, non una persona: la stessa persona può essere due attori. Prendeteli dalla sezione "utenti e ruoli" della richiesta cliente.*

| Attore | Cosa ottiene dal sistema |
| :---- | :---- |
| Operatore logistico | crea e assegna/riassegna le spedizioni le modifica e annulla, classifica i problemi delle spedizioni assegnandogli anche delle note e motivi,modifica lo stato delle spedizioni, visualizza lo storico e posizione del corriere quando il suo pacco è in consegna, inserisce i clienti mittenti e destinatari e aggiorna gli stati delle spedizioni e inserisce motivi e note qualora necessari per certi cambio stato  |
| Corriere | contrassegna lo stato dei pacchi in ritirato per quelli appena ritirati, in consegna per spedizioni in consegna e consegnato per le spedizioni appena consegnate e non consegnato per quelle non riuscite e imposta tentativi di ritiro e di consegna con motivi obbligatori e note obbligatorie e non, per certi stati |
| Cliente destinatario | monitora stato delle sue spedizioni |
| Amministratore | gestisce utenti disattivando o creandone di nuovi le configurazioni visualizza storico e gestisce le liste di motivi e le sedi e l’assegnazione di esse agli utenti |

## Casi d'uso

*Formato minimo: attore \+ azione \+ risultato osservabile. Un caso d'uso senza attore è una funzione che nessuno ha chiesto; un attore senza casi d'uso è un ruolo inutile. Numerateli: li richiamerete nel backlog.*

### UC1 — creazione *spedizione*

> *Esempio: il tecnico aggiorna lo stato di un intervento assegnato e registra le note di lavorazione; il segnalatore vede il nuovo stato.*  
> 

- **Attore**: Operatore logistico  
- **Precondizione**: *deve aver inserito i dati di spedizione in maniera corretta*  
- **Risultato osservabile**: *crea una nuova spedizione non assegnata ancora a nessuno*

### UC2 — *assegnazione spedizione*

- **Attore**: Operatore logistico  
- **Precondizione**: ci devono essere spedizioni non ancora assegnate a nessuno oppure anche spedizioni già assegnate e ritirate  
- **Risultato osservabile**: assegna/riassegna le spedizioni ai corrieri e questi si ritrovano le spedizioni da fare

### UC3 — *ritiro spedizione* 

- **Attore**:  Corriere  
- **Precondizione**: ha dei ritiri assegnati  
- **Risultato osservabile**: contrassegna le spedizioni come ritirate appena le ha ritirate

### UC4 —  *spedizione in consegna*

- **Attore**:  Corriere  
- **Precondizione**: ha delle spedizioni da consegnare contrassegnate come ritirate  
- **Risultato osservabile**: contrassegna le spedizioni come in consegna 

### 

### UC5 — *consegna spedizione*

- **Attore**:  Corriere  
- **Precondizione**: se ha delle spedizioni che ha appena consegnato  
- **Risultato osservabile**: contrassegna le spedizioni come consegnate

### UC6 — *operatore monitora spedizione*

- **Attore**:  operatore   
- **Precondizione**: se ha delle spedizioni in consegna   
- **Risultato osservabile**: visualizza la posizione del corriere nelle spedizioni in consegna 

### 

### UC7 — *reso spedizione non consegnata* 

- **Attore**:  Operatore logistico  
- **Precondizione**: il pacco viene contrassegnato dal corriere come non consegnato e rimane in giacenza per tot giorni  
- **Risultato osservabile**: riorganizza una nuova spedizione per restituire il pacco al mittente 

### UC8 — *corriere tenta di consegnare*

- ### **Attore**:  Operatore logistico

- **Precondizione**: il pacco viene contrassegnato dal corriere come in consegna e non riesce a consegnarlo e segna un tentativo  
- **Risultato osservabile**:   
- Rimette il pacco in ritirato e smette cosi di condividere la propria spedizione

### UC9 — *corriere perde il pacco*

- **Attore**:  Operatore  
- **Precondizione**: il pacco viene perso dal corriere  
  **Risultato osservabile**: l’operatore lo mette in perso cosi che l’operatore logistico possa fare il reso

### UC10 — *spedizione archiviata*

- **Attore**:  piattaforma  
- **Precondizione**: la spedizione si trova in non consegnata persa o annullata o consegnata   
- **Risultato osservabile**:la spedizione viene messa subito nello storico visibile soltanto all’amministratore e all’operatore

### UC11 — gestione utenti e impostazioni

- **Attore**:  Amministratore  
- **Precondizione**: deve avere i privilegi massimi  
  **Risultato osservabile**:gestisce utenti configurazioni sedi e motivi consulta lo storico senza poter pero modificare nulla

### UC12 — *spedizione impossibile da ritirare*

- **Attore**: Operatore  
- **Precondizione**: il corriere non riesce a ritirare  
- **Risultato osservabile**: la spedizione rimane in non assegnata fino ad un massimo di 3 tentativi poi verrà annullata dall operatore

### UC13 — *spedizione modificata*

- **Attore**:  Operatore  
- **Precondizione**: La spedizione è gia stata creata ma non è ancora ritirata  
- **Risultato osservabile**: i campi della spedizione vengono modificati e le modifiche tracciate nello storico

### UC14 — *spedizione annullata*

- **Attore**:  Operatore  
- **Precondizione**: La spedizione non si è potuta ritirare in 3 tentativi o il cliente mittente ne ha chiesto l’annullamento  
- **Risultato osservabile**: la spedizione viene annullata dall’operatore e rimane visibile solo a lui e all’amministratore 




*Aggiungete altri UC quanti servono. Un progetto reale ne avrà molti più di tre: oggi bastano i principali, quelli che spiegano il senso del sistema a chi non lo conosce.*