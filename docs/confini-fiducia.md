

|  |  |
| :---- | :---- |
| **Progetto / cliente** | LastMileDelivery (Veloce24 S.r.l.) |
| **Team** | GLS |
| **Data** | 09/12/2026 |

## Confini di fiducia

*Un confine di fiducia è ogni punto del diagramma dove i dati passano da un lato che considerate fidato a un lato che non lo è (o lo è meno). Per ciascuno: cosa c'è dentro, cosa c'è fuori, cosa va verificato quando lo si attraversa.*

| \# | Confine | Dentro (fidato) | Fuori (non fidato) | Cosa si verifica attraversandolo |
| :---- | :---- | :---- | :---- | :---- |
| 1 | Browser/app → Ingress → servizi utenti e spedizioni (`/api/...`) | servizi, database | browser e app dell'utente, qualunque richiesta HTTP diretta (anche `curl` senza passare dall'app) | HTTPS sull'Ingress (`http` rimandato a `https`); **autenticazione**: token firmato, non scaduto, con la sessione ancora aperta nel database a ogni richiesta (401); **autorizzazione** per ruolo lato server, **prima** di leggere i dati della richiesta (403, tracciato nel log di audit); **validazione** dei dati (400 con il campo sbagliato). Pubblici solo login e recupero password come endpoint.  |
| 2 | Browser → pagina del frontend (`/`) | file dell'app serviti dal nostro nginx | front-end eseguito nel browser  | si verifica che le pagine vengano date e che la pagina non si può incorniciare in un altro sito (`X-Frame-Options: DENY`, `frame-ancestors 'none'`), il browser non indovina il tipo dei file (`nosniff`), l'indirizzo con il token di recupero non esce nel `Referer` (`no-referrer`).  |
| 3 | Servizio spedizioni ↔ servizio utenti (`/interno/...`) | l'altro servizio, dentro il cluster | chiunque arrivi da fuori, qualunque chiamante senza la chiave | si verifica che i due microservizi si parlino correttamente |
| 4 | Servizi → database | database | il servizio stesso, se compromesso | utente del database non superutente con privilegi minimi (niente `DELETE`) e trigger che funzionano in modo corretto  |
| 5 | Servizi e app → librerie di terze parti | codice nostro | codice delle dipendenze (Go: `pgx`, `x/crypto`; Flutter: `http`, `flutter_map`, `latlong2`, `web`) e immagini di base | versioni fissate nei lockfile (`backend/go.sum`, `flutter_app/pubspec.lock`) e nei tag delle immagini. **Controllo delle vulnerabilità note non ancora fatto**: per ora è un confine solo disegnato (voce 5\) |

*Collegate ogni confine, dove potete, a una riga della checklist in `docs/security-review.md`: un confine senza un controllo verificato in checklist è un confine solo disegnato, non ancora protetto.*

## Cosa cambia rispetto alla v1 di lezione 1

Il diagramma della lezione 1 aveva un solo backend e un solo database, senza reverse proxy: non diceva da dove arriva il traffico non fidato, e i confini del 25/11 non dicevano cosa c'è dentro e fuori. Oggi ogni confine dice cosa c'è dentro, fuori e cosa si verifica; il ruolo si controlla prima dei dati la pagina del frontend è diventata un confine, e quello delle dipendenze è ancora solo disegnato.  
