# Backlog iniziale — Lastmile Delibery / Veloce24

|  |  |
| :---- | :---- |
| **Team** | *(GLS, Micheal Nardelli,Dennis Pasquali,Christian Pellegrini,Mohammad Reddad Amine,Francesco Platerot,Gianluca Vivaldi)* |
| **Cliente** | *Veloce24* |
| **Data** | 23/11/2026 |

*8-10 voci, ordinate per valore e rischio: prima le cose che fanno paura, perché sono quelle che possono far cambiare l'architettura. Ogni voce deve avere un "Fatto quando" verificabile — se non sapete come si verifica, la voce non è pronta.*

## Formato

Come \<attore\> voglio \<azione\> per \<beneficio\>

Fatto quando:

\- ...

\- ...

> **Esempio** Come tecnico voglio vedere solo gli interventi assegnati a me, per non perdere tempo tra le segnalazioni altrui. **Fatto quando:** la lista mostra solo i miei interventi · un tecnico non vede quelli di un collega nemmeno chiamando l'API a mano · la lista è ordinata per priorità.

## Voci

### 1\. Come utente accedere alla mia area per svolgere le mie azioni **Fatto quando:** Ogni utente dell app riesce con le sue credenziali ad autenticarsi alla sua area e non a quelle degli altri 

>   
Rischio: Alto

2\. Come utente voglio fare logout dalla mia area per accedere con un altro account **Fatto quando:** Ogni utente dell’app riesce ad accedere con più di 1 account diverso

Rischio: Basso

3\. Come utente voglio aver un metodo per poter entrare se dimentico la password **Fatto quando:** Ogni utente dell’app riesce a rientrare rimettendo una nuova password  
Rischio: Medio

4\. Come operatore logistico voglio poter creare nuove spedizioni nella mia area relativa ad una sede **Fatto quando:** l’operatore logistico riesce ad inserire i dati corretti nel form e l'operatore vede la spedizione appena creata non ancora assegnata a nessuno o assegnata a qualcuno con i dati validati a backend   
>   
Rischio: Alto 

### 5\. Come utente voglio vedere le spedizioni che devo vedere e inerenti alla mia sede se sono corriere e stessa cosa per le modifiche su di esse se sono operatore e corriere altrimenti di tutte le sedi se sono l’ amministratore e se sono il destinatario solo quelle indirizzate a me e il loro stato e poterle filtrare per data numero ecc

**Fatto quando:** l’utente vede solo le sue spedizioni e le può filtrare e ricercare per data corriere numero ordine e stato  
Rischio: Alto

6\. Come operatore voglio poter annullare una spedizione appena creata che non é stata ritirata **Fatto quando:** l’operatore la può mettere come disdetta se non già ritirata  
>   
Rischio: Basso

>   
7\. Come operatore logistico voglio poter riassegnare/assegnare le spedizioni ai corrieri che non sono ancora state assegnate a nessuno   
**Fatto quando:** L'operatore logistico può riassegnare/assegnare le spedizioni e i corrieri vedono tra le spedizioni quelle che l' operatore gli ha assegnato  
>   
Rischio: alto 

8\. Come operatore logistico devo poter inserire e modificare i dati su clienti mittenti e destinatari tranne la loro password e sulla spedizione finchè non è stata ritirata **Fatto quando:** I corrieri amministratori e clienti destinatari vedono i cambiamenti fatti e lo storico dei cambiamenti 

Rischio: medio

9\. Come operatore voglio poter contrassegnare le spedizioni in ritirate dopo un tentativo di consegna, assegnate dopo un assegnazione, perse se erano in consegna o ritirate e sono state perse oppure annullata se non era in ritirata  Fatto quando: L operatore può modificare gli stati e il corriere può vederli e rifare i nuovi tentativi di consegna

Rischio: alto 

### 10\. Come corriere voglio poter contrassegnare le spedizioni in ritirate, in consegna, e consegnate oppure non consegnate e mettere anche il numero di tentativi di consegna e di ritiro nel caso in cui non riesco a ritirarle 

**Fatto quando:** Il corriere può modificare gli stati e l'operatore può vederli insieme ai tentativi  
>   
>   
Rischio alto

11\.  Come corriere voglio poter condividere la mia posizione in tempo reale quando la spedizione é in consegna **Fatto quando:** l’operatore vede la posizione GPS non appena la spedizione diventa in consegna  
>   
Rischio medio

12\. Come operatore logistico voglio poter visualizzare il tracking dei corrieri sulle spedizioni in consegna  
**Fatto quando:** Vedo la posizione delle spedizioni in consegna   
>   
Rischio medio

13\. Come operatore logistico voglio avere i suggerimenti dall’AI per classificare problematiche interne e per fare il riassunto delle note operative **Fatto quando:** l’operatore vede i suggerimenti

Rischio basso

14\. Come applicazione devo archiviare lo storico con ogni modifica sulla spedizione tracciata e l'operatore e l'amministratore devono poterlo vedere e non eliminare e l operatore vede solo quello della sua sede e l amministratore vede quello di tutte le sedi   
**Fatto quando:** lo storico viene impostato automaticamente e la tabella nel db si riempie 

Rischio: medio 

15\. Come operatore e corriere voglio inserire delle note operative interne sulla spedizione che sono obbligatorie solo per i passaggi di stato in persa non consegnata e annullata e in questi tre casi va dato un motivo all'utente scelto da una lista che l’amministrare puo modificare **Fatto quando:** anche gli altri operatori vedono le note e non l’utente destinatario che vede solo i motivi e l'amministratore può modificare la lista dei motivi a livello globale per tutte le sedi

Rischio basso

16\. Come amministratore voglio poter disattivare creare nuovi utenti e gestire le configurazioni per sede sede  **Fatto quando:** Gli utenti che crea l' amministratore effettivamente poi possono essere usati e le sue modifiche hanno effetto sulle funzionalità dell' applicativo per  gli utenti e sugli utenti stessi

Rischio alto

17\. L'operatore deve poter contrassegnare le spedizioni in annullata non consegnata e persa in reso **Fatto quando:** Gli operatori vedono le spedizioni per cui bisogna fare il reso con lo stato corretto 

Rischio basso

18\. Come amministratore voglio poter cambiare sede agli utenti e disattivare le sedi e crearne di nuove **Fatto quando:** Gli utenti ci lavorano finche non hanno piu spedizioni e non possono piu creare spedizioni quando la sede per cui lavorano è disattivata oppure non possono piu accedere a quella sede se gli è stata cambiata e l’amministratore se ne crea una nuova puo assegnarla a nuovi utenti 

Rischio basso

