# Configurazione — LastMileDelivery

|  |  |
| :---- | :---- |
| **Progetto** | LastMileDelivery — gestione delle spedizioni dell'ultimo miglio per Veloce24 |
| **Team** | GLS |
| **Data** | 07/12/2026 |
| **Versione** | v2 |

## Variabili d'ambiente

| Variabile | Scopo | Default | Obbligatoria | Ambiente(i) |
| :---- | :---- | :---- | :---- | :---- |
| `DATABASE_URL` | stringa di connessione al database per i servizi backend   | nessuno | Sì | DEV/TEST/PROD — valore diverso in ognuno. DEV: scritta nel `docker-compose.yml` TEST: Secret `utenti-secret` e `spedizioni-secret` PROD: gli stessi Secret verso i database di PROD, con password nuove |
| `DATABASE_URL_<n>` | stringa di connessione al database di un altro gruppo di sedi per il servizio spedizioni | nessuno | No | DEV/TEST/PROD — valore diverso in ognuno.  |
| `GRUPPO_SPEDIZIONI` | serve a dire a un database delle spedizioni **appena creato** quale gruppo di sedi contiene. Con quell'informazione il database fa partire i suoi id da un numero diverso da quello degli altri database. Letta **solo alla prima creazione** del container fa partire gli id da `n × 10^12 + 1`. Cambiarla dopo non fa niente: il gruppo di un database non si cambia. | 0 | No | Rimane la stessa tra ambienti cambia tra i db dei vari ambienti |
| `URL_SERVIZIO_SPEDIZIONI` | url per fare in modo che il servizio utenti possa contattare internamente il servizio spedizioni | nessuno | Sì | DEV: `http://spedizioni:8080` (nome del servizio nel compose); TEST e PROD: `http://spedizioni-svc:8080` (nome del Service) |
| `URL_SERVIZIO_UTENTI` | url per fare in modo che il servizio spedizioni possa contattare internamente il servizio utenti | nessuno | Sì | DEV: `http://utenti:8080`; TEST e PROD: `http://utenti-svc:8080` |
| `CHIAVE_INTERNA` | chive che identifica le chiamate tra i 2 microservizi utenti e spedizioni | nessuno | Sì | DEV/TEST/PROD — valore diverso in ognuno, uguale tra i due servizi dello stesso ambiente |
| `JWT_SEGRETO` | utenti, spedizioni: il servizio utenti firma i token, tutti e due li verificano. Almeno 32 caratteri, **uguale** per i due servizi. È un **secret**. | nessuno | Sì | DEV/TEST/PROD — valore diverso in ognuno, uguale tra i due servizi dello stesso ambiente |
| `DURATA_TOKEN` | imposta la durata in minuti del token jwt prima di essere rinnovato | `15m` | No | uguale in tutti: `15m` |
| `DURATA_SESSIONE` | quanto dura una sessione dal login (non meno di `DURATA_TOKEN`). Oltre, si rifà il login | `12h` | No | uguale in tutti: `12h`  |
| `CORS_ORIGIN` | url che il browser dell’utente puo utilizzare per inviare le richieste al backend  | nessuno | Sì | DEV/TEST/PROD — valore diverso,  |
| `LISTEN_ADDR` | indirizzo e porta su cui i microservizi del backend si mettono in ascolto | `0.0.0.0:8080` | No | uguale in tutti: `0.0.0.0:8080` |
| `LINK_RECUPERO_PASSWORD` | pagina del **frontend** a cui punta il link della mail di recupero password. Il backend vi aggiunge `?token=<token>` l'app legge il token e mostra "nuova password". | `http://localhost:5173/` | No | DEV: non impostata (predefinito); TEST `https://test.lastmile.veloce24.example/`; PROD `https://lastmile.veloce24.example/` (segnaposto) |
| `IDENTITA_HEADER_SVILUPPO` | flag che se impostato su `attiva` accetta gli header `X-Id-*` come forma di autorizzazzione e autenticazione per il backend  | attiva solo in dev altrimenti disattivata | No | DEV `attiva`; TEST e PROD `disattiva` |
| `SMTP_HOST` | indirizzo del server di posta per le mail con le credenziali dei nuovi account e con il link di recupero password.  | nessuno | No | diversa per i vari ambienti |
| `SMTP_PORT` | porta del server di posta. | `587` | No | uguale per tutti gli ambienti |
| `SMTP_UTENTE` | utente del server di posta. | nessuno | No | diversa per i vari ambienti  |
| `SMTP_PASSWORD` | password del server di posta.  | nessuno | No | diversa per i vari ambienti  |
| `SMTP_MITTENTE` | utenti: indirizzo del mittente delle mail. | `noreply@veloce24.test` | No | uguale per i vari ambienti  |
| `POSTGRES_USER` | utente creato al primo avvio del database. | nessuno | Sì | solo DEV in `config/dev/dev.env` |
| `POSTGRES_PASSWORD` | password dell’utente creato al primo avvio | nessuno | Sì | solo DEV, in `config/dev/dev.env` |
| `POSTGRES_DB` | nome del database creato al primo avvio. | nessuno | Sì | solo DEV, in `config/dev/dev.env` |
| `APP_DB_USER` | utente del db usato dal backend  | nessuno | Sì | diverso per ambiente |
| `APP_DB_PASSWORD` | password dell’ utente del db usato dal backend | nessuno | Sì | diverso per ambiente |
| `DB_PORT` | porta del PC su cui viene pubblicato il database globale. | `5432` | No | solo DEV |
| `DB_SPEDIZIONI_PORT` | porta del PC su cui viene pubblicato il database delle spedizioni. | `5433` | No | solo DEV |
| `DB_SPEDIZIONI_1_PORT` | porta del database su cui viene pubblicato il database delle spedizioni del gruppo 1  | `5434` | No | solo DEV |
| `API_BASE` | dice al front end l’url di dove si trova il backend per fare le chiamate api  | usa lo stesso indirizzo del front end  | No | diversa per ambiente  |

L'elenco completo delle variabili, senza valori veri, è `.env.example`.

## Dove vive la configurazione, per ambiente

### DEV

file con secret e configurazioni config/dev/dev.env letto da docker compose \--env-file; le variabili fisse del DEV (DATABASE\_URL, URL\_SERVIZIO\_\*, LISTEN\_ADDR) sono scritte nel docker-compose.yml. Gira sul portatile: i database, i due microservizi, il frontend e il gateway, un container per servizio, nel compose del progetto. Dati finti e database locali. Rispetto agli altri ambienti: HTTP senza certificato (`http://localhost:8080`), header `X-Id-*` di sviluppo accettati (`IDENTITA_HEADER_SVILUPPO=attiva`), mail nel log.

### TEST

file di configurazione configmap-test.yaml  file con i secret secret-test.yaml Dati di prova realistici, in database esterni al cluster.

TEST è costruito come PROD: namespace suo, stesse immagini con lo stesso tag, stesse repliche (2 utenti, 3 spedizioni, 2 frontend, da k8s/base), HTTPS con un certificato Let's Encrypt chiesto da cert-manager. Cambiano solo i valori, i Secret e i dati. 

### PROD 

file di configurazione `configmap-prod.yaml e file con i secret secret-prod.yaml` Dati reali, in database esterni senza dati di prova (`DATI=nessuno`), con i backup automatici del servizio del database. Repliche e certificato Let's Encrypt come in TEST. namespace, url registry delle immagini host ingress e del certificato diversi con quelli di test 

Secret

- **DATABASE\_URL** (utenti, spedizioni): contiene utente e password del database.  
  - DEV: scritta nel docker-compose.yml come postgres://\${APP\_DB\_USER}:\${APP\_DB\_PASSWORD}@...; la password vive in config/dev/dev.env, non versionato (.gitignore), e il compose la sostituisce con \--env-file.  
  - TEST/PROD: chiave DATABASE\_URL dei Secret Kubernetes utenti-secret e spedizioni-secret, passati al container come variabili d'ambiente (envFrom nel Deployment).  
- **DATABASE\_URL\_\<n\>** (spedizioni, un database per gruppo di sedi): come DATABASE\_URL.  
  - DEV: DATABASE\_URL\_1 in config/dev/dev.env (solo con il profilo gruppo1).  
  - TEST/PROD: una chiave per gruppo in spedizioni-secret.  
- **JWT\_SEGRETO** (utenti, spedizioni): chiave che firma e verifica i token; chi la conosce può creare token validi per chiunque. Almeno 32 caratteri, uguale nei due servizi, diversa in ogni ambiente.  
  - DEV: config/dev/dev.env, generata da chi sviluppa.  
  - TEST/PROD: Secret backend-comune-secret, letto da tutti e due i Deployment (envFrom).  
- **CHIAVE\_INTERNA** (utenti, spedizioni): protegge le rotte /interno tra i due servizi. Almeno 32 caratteri, uguale nei due servizi, diversa in ogni ambiente.  
  - DEV: config/dev/dev.env.  
  - TEST/PROD: Secret backend-comune-secret.  
- **SMTP\_PASSWORD** (con SMTP\_UTENTE, servizio utenti): credenziali del server di posta.  
  - DEV: righe SMTP\_\* facoltative in config/dev/dev.env (senza, le mail finiscono nel log).  
  - TEST: facoltative, in utenti-secret. PROD: necessarie, in utenti-secret.  
- **POSTGRES\_PASSWORD** (immagine del database): password del superutente creato al primo avvio.  
  - Solo DEV, in config/dev/dev.env. In TEST/PROD i database sono esterni: la password dell'amministratore la chiede db/inizializza.sh a terminale e non viene salvata in nessun file.  
- **APP\_DB\_PASSWORD**: password dell'utente normale del backend (APP\_DB\_USER), quello delle DATABASE\_URL.  
  - DEV: config/dev/dev.env, usata dall'immagine del database e dal compose.  
  - TEST/PROD: si passa una volta a db/inizializza.sh; poi compare solo dentro le DATABASE\_URL dei Secret.

- **Chiave del certificato HTTPS** (TEST/PROD): Secret lastmile-tls, creato e rinnovato da cert-manager nel cluster; mai nel repository.

## Comportamento all'avvio

Se manca una variabile obbligatoria (`CORS_ORIGIN`, `JWT_SEGRETO`, `CHIAVE_INTERNA`, `URL_SERVIZIO_SPEDIZIONI` o `URL_SERVIZIO_UTENTI`, `DATABASE_URL`) o un valore non è valido, il servizio si ferma subito (codice di uscita 1\) con un messaggio chiaro, invece di partire e rispondere male alla prima richiesta. I servizi controllano le variabili in quest'ordine e si fermano alla prima che manca. 

Le variabili facoltative non fermano il servizio.

## Guasto diagnosticato

**Guasto introdotto.** In TEST (Kubernetes di Docker Desktop, namespace `lastmile-test`, `kubectl apply -k config/test`, database esterni al cluster preparati con `db/inizializza.sh` e `DATI=prova`). Prima del guasto il login rispondeva `200` e `GET /api/spedizioni` `200` con le 4 spedizioni di prova, completate con sede e mittente chiesti al servizio utenti. Nella ConfigMap `backend-config` abbiamo cambiato `URL_SERVIZIO_UTENTI` da `http://utenti-svc:8080` a `http://utenti:8080`, il nome usato dal servizio nel `docker-compose.yml` del DEV, e riavviato il servizio spedizioni:

Nel cluster non c'era l'Ingress controller: le richieste sono passate dai dei port-forward 

- **Sintomo**: l'elenco delle spedizioni risponde `503`, mentre per Kubernetes è tutto a posto: i 7 Pod sono `Running` e `READY 1/1`. Il login (servizio utenti) risponde `200` e `/ready` del servizio spedizioni `{"stato":"pronto"}`.

```
$ kubectl get pods
NAME                          READY   STATUS    RESTARTS   AGE
frontend-7d8b5ddd6-m5sht      1/1     Running   0          4m35s
frontend-7d8b5ddd6-zjbcc      1/1     Running   0          4m34s
spedizioni-55cd9cbc59-rwpvz   1/1     Running   0          20s
spedizioni-55cd9cbc59-s4n98   1/1     Running   0          35s
spedizioni-55cd9cbc59-szqvm   1/1     Running   0          49s
utenti-79976b4d5f-mfwxt       1/1     Running   0          4m35s
utenti-79976b4d5f-sdnbl       1/1     Running   0          4m34s

$ curl -i localhost:18182/api/spedizioni -H "Authorization: Bearer $TOKEN"
HTTP/1.1 503 Service Unavailable
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Referrer-Policy: no-referrer
Retry-After: 5
Vary: Origin
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
Date: Mon, 07 Dec 2026 11:20:12 GMT
Content-Length: 47

{"errore":"servizio non disponibile, riprova"}
```

- **Ipotesi**: il `503` è un JSON del servizio spedizioni, non un errore di rete. Il suo database risponde (`/ready` lo controlla), e il servizio utenti con il suo database pure (il login funziona). L'elenco però ha bisogno anche del servizio utenti, che gli dà nomi e sede (`/interno/risolvi`). Componenti nel percorso: port-forward → servizio spedizioni → Service `utenti-svc` → servizio utenti. Ipotesi: il servizio spedizioni non raggiunge il servizio utenti.  
    
- **Verifica**: un pezzo alla volta. Il log del servizio spedizioni conferma l'ipotesi e mostra l'indirizzo che usa:

```
$ kubectl logs deploy/spedizioni -c spedizioni --tail=6
Found 3 pods, using pod/spedizioni-55cd9cbc59-szqvm
2026/12/07 11:19:24 ATTENZIONE: SMTP_HOST non impostata, le mail non partono (e non finiscono nel log)
2026/12/07 11:19:25 collegamento a PostgreSQL riuscito (DATABASE_URL)
2026/12/07 11:19:25 servizio spedizioni avviato su 0.0.0.0:8080
2026/12/07 11:20:12 audit utente=operatore:1 azione=accesso_rifiutato percorso=/api/spedizioni motivo=servizio_utenti_non_disponibile:_Post_"http://utenti:8080/interno/risolvi":_cont
2026/12/07 11:20:12 servizio utenti non disponibile: Post "http://utenti:8080/interno/risolvi": context deadline exceeded (Client.Timeout exceeded while awaiting headers): GET /api/spedizioni
```

  Il servizio utenti ha i suoi Pod dietro il Service:

```
$ kubectl get endpoints utenti-svc
Warning: v1 Endpoints is deprecated in v1.33+; use discovery.k8s.io/v1 EndpointSlice
NAME         ENDPOINTS                           AGE
utenti-svc   10.244.0.29:8080,10.244.0.31:8080   4m45s
```

  Il valore che il servizio spedizioni ha letto all'avvio non è quello corretto

```
$ kubectl get configmap backend-config -o jsonpath='{.data.URL_SERVIZIO_UTENTI}'
http://utenti:8080
```

```
$ kubectl run prova-rete --rm -i --restart=Never --image=postgres:16-alpine --command -- sh -c '<comandi>'

# wget -q -T 5 -O- http://utenti:8080/health
wget: bad address 'utenti:8080'
# wget -q -T 5 -O- http://utenti-svc:8080/health
{"stato":"ok"}

# nslookup utenti-svc            (righe Name e Address)
Name:	utenti-svc.lastmile-test.svc.cluster.local
Address: 10.96.208.187
# nslookup utenti                (righe di errore, senza le ripetizioni)
** server can't find utenti.svc.cluster.local: NXDOMAIN
** server can't find utenti.cluster.local: NXDOMAIN
** server can't find utenti.lastmile-test.svc.cluster.local: NXDOMAIN
# nslookup utenti.               (senza i domini di ricerca: 5 secondi)
*** Can't find utenti.: No answer
```

  Il nome `utenti` nel cluster non esiste. L'ultima ricerca, fuori dal cluster, resta 5 secondi senza risposta

- **Causa**: il problema è il valore di `URL_SERVIZIO_UTENTI` nella ConfigMap di TEST, che aveva il valore del DEV: `utenti` è il nome del servizio nel docker compose, in Kubernetes il Service si chiama `utenti-svc`. Il codice questa volta non c'entra: è un problema di configurazione. All'avvio il servizio controlla solo che la variabile non sia vuota, e `/ready` guarda il database, non l'altro servizio: per questo i Pod risultavano pronti.  
    
- **Correzione**: riapplicare la ConfigMap e riportare la variabile al valore corretto e poi riavviare il servizio spedizioni, che legge le variabili solo all'avvio.

```
$ kubectl apply -k config/test
namespace/lastmile-test unchanged
configmap/backend-config configured
service/frontend-svc unchanged
service/spedizioni-svc unchanged
service/utenti-svc unchanged
deployment.apps/frontend unchanged
deployment.apps/spedizioni unchanged
deployment.apps/utenti unchanged
ingress.networking.k8s.io/lastmile-ingress unchanged

$ kubectl rollout restart deploy/spedizioni
deployment.apps/spedizioni restarted
```

  adesso: `GET /api/spedizioni` risponde `200` con le 4 spedizioni (la prima `ORD-4`, sede "Veloce24 Trento"), e nel log del servizio spedizioni non ci sono più errori.

