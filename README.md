# LastMileDelivery

| | |
|---|---|
| **Cliente** | Veloce24 S.r.l. |
| **Team** | GLS |
| **Membri** | Dennis Pasquali, Francesco Plateroti, Michael Nardelli, Gianluca Vivaldi, Mohammed Amine Reddad, Christian Pellegrini |
| **Data** | 03/11/2026 |
| **Versione** | v0.3 |

## Cosa fa questo progetto

Centralizza le spedizioni urbane di Veloce24 e il loro ciclo di vita, oggi gestiti con fogli condivisi e telefonate:

- l'operatore crea le spedizioni, le assegna ai corrieri e le monitora;
- il corriere ritira, consegna e registra i tentativi non riusciti;
- il cliente destinatario segue lo stato delle sue spedizioni;
- l'amministratore consulta spedizioni e storico.

Ogni cambio di stato e ogni modifica restano nello storico, con autore, data, valore precedente e valore nuovo.

## Stack

```
Backend:   Go 1.26 (net/http, pgx v5), due microservizi: utenti e spedizioni
Frontend:  Flutter 3.27, web (operatori, corrieri, amministratore, destinatari)
Database:  PostgreSQL 16: globale, e spedizioni (uno per gruppo di sedi)
Deploy:    Docker, Kubernetes
```

Il servizio **utenti** (database globale) fa il login e gestisce utenti, clienti, sedi e
motivi; il servizio **spedizioni** (database delle spedizioni) gestisce spedizioni,
indirizzi di ritiro e consegna, note, storico, impostazioni delle sedi e posizione dei
corrieri. Si parlano solo con le rotte `/interno`. Le sedi possono essere divise in gruppi,
ognuno con il suo database delle spedizioni (mappa sede → database); con il solo gruppo 0
c'è un unico database delle spedizioni. Perché e come: [docs/microservizi.md](docs/microservizi.md).

## Requisiti

Le versioni con cui il progetto è costruito e provato. Quando una versione è scritta in un
file del repository, il riferimento è quel file.

| Strumento | Versione | Serve per | Dove è fissata |
| :-- | :-- | :-- | :-- |
| Docker (Docker Desktop su Windows e macOS, Docker Engine su Linux) con il plugin Compose (`docker compose`, non il vecchio `docker-compose`) | provato con Docker 29.9.3 e Compose v5.7.0 | avviare il DEV, costruire le immagini | — |
| Go | 1.26.4 | test del backend (le immagini lo compilano da sole) | `backend/go.mod`; immagine `golang:1.26-alpine` |
| Flutter, con Dart | 3.27.0 (Dart 3.6.0), canale stable | lanciare e provare l'app (`flutter run`, `flutter test`) | `flutter_app/Dockerfile` (`ghcr.io/cirruslabs/flutter:3.27.0`) |
| Google Chrome | una versione recente | `flutter run -d chrome` | — |
| PostgreSQL | 16 | i database: in DEV nei container, in TEST e PROD esterni | `db/Dockerfile` (`postgres:16`) |
| Kubernetes: MicroK8s, oppure il Kubernetes di Docker Desktop o minikube | 1.28 o successiva | TEST e PROD | — |
| kubectl, con kustomize integrato | la stessa versione minore del cluster, al massimo una di differenza; provato con v1.36.1 (Kustomize v5.8.1) | `kubectl apply -k` | — |
| ingress-nginx | controller v1.12.1 | Ingress su Docker Desktop e minikube (su MicroK8s c'è l'addon `ingress`) | [docs/deploy-kubernetes.md](docs/deploy-kubernetes.md#ingress-controller) |
| cert-manager | v1.16.2 | certificati Let's Encrypt di TEST e PROD | sezione TEST, punto 3 |

Kubernetes 1.28 è la versione più vecchia supportata sia da ingress-nginx 1.12.1 sia da
cert-manager 1.16.2. Su MicroK8s il comando è `microk8s kubectl` (oppure si crea l'alias
`kubectl`).

Le altre immagini le scarica Docker durante la build o l'avvio, non vanno installate:
`golang:1.26-alpine` e `gcr.io/distroless/static-debian12:nonroot` (servizi),
`ghcr.io/cirruslabs/flutter:3.27.0` e `nginxinc/nginx-unprivileged:1.27-alpine`
(frontend), `postgres:16` (database del DEV), `nginx:1.27.3-alpine` (gateway del DEV),
`postgres:16-alpine` (initContainer nel cluster e `db/inizializza.sh`).

## Gli ambienti

Lo stesso codice gira in tre ambienti. Cambiano dove gira, la configurazione e i dati:

| | DEV | TEST | PROD |
| :-- | :-- | :-- | :-- |
| **A cosa serve** | sviluppare e lanciare i test sul proprio PC | provare una versione come la vedrà il cliente, prima di rilasciarla | il servizio vero, con dati reali |
| **Dove gira** | docker compose sul portatile | cluster Kubernetes, namespace `lastmile-test` | cluster Kubernetes, namespace `lastmile-prod` |
| **Come si avvia** | `docker compose --env-file config/dev/dev.env up --build` | `kubectl apply -k config/test` | `kubectl apply -k config/prod` |
| **Configurazione** | `config/dev/dev.env` (da `config/dev/dev.env.example`, ignorato da git) | `config/test/`: `configmap-test.yaml` + Secret creati a mano (esempio in `secret-example-test.yaml`) | `config/prod/`: `configmap-prod.yaml` + Secret creati a mano (esempio in `secret-example-prod.yaml`) |
| **Immagini** | `lastmile/utenti:2.5.0`, `lastmile/spedizioni:2.5.0`, `lastmile/frontend:1.6.0`, costruite una volta da `docker compose build` | le stesse, con lo stesso tag, nel registry del cluster | le stesse provate in TEST, con lo stesso tag, nel registry di produzione |
| **Indirizzo** | `http://localhost:8080` | `https://lastmile.test` | dominio del cliente (da decidere) |
| **Database** | container del compose sul portatile | PostgreSQL esterni al cluster | PostgreSQL esterni al cluster, separati da quelli di TEST |
| **Dati** | dati di prova (Trento e Bolzano) | dati di prova | solo lo schema: il primo amministratore si crea a mano |
| **Accesso** | login, oppure header `X-Id-*` senza login | solo login | solo login |
| **Certificato** | nessuno (HTTP) | Let's Encrypt | Let's Encrypt |

Si sale sempre nello stesso ordine: una modifica si prova in DEV, poi in TEST e solo dopo
va in PROD, con la stessa immagine provata in TEST. Così in produzione arriva solo codice
che ha già girato in un ambiente uguale.

Le password non stanno mai nel repository: in DEV sono in `config/dev/dev.env`, che resta sul
portatile; in TEST e PROD sono nei Secret del cluster, creati a mano da chi lo gestisce.

Il DEV tiene i database in container accanto ai servizi, perché è comodo e i dati sono
usa-e-getta; in TEST e PROD i database stanno fuori dal cluster, su un servizio che si
occupa di repliche e backup (il perché è nella sezione TEST).

## DEV: sul proprio PC

Il DEV riproduce il cluster sul portatile, con docker compose: i due microservizi separati,
i loro database e un gateway al posto dell'Ingress. Così si sviluppa con la stessa
architettura di TEST e PROD (due servizi che si chiamano in rete, un solo indirizzo
d'ingresso) senza dover avere un cluster.

**Serve:** Docker con il plugin Compose. Go serve solo per lanciare i test, Flutter solo
per l'app (versioni in [Requisiti](#requisiti)).

### 1. Configurazione locale (solo la prima volta)

```bash
cp config/dev/dev.env.example config/dev/dev.env              # bash
Copy-Item config/dev/dev.env.example config/dev/dev.env       # PowerShell
```

Aprite `config/dev/dev.env` e compilate i valori vuoti (le istruzioni sono nel file):

- `POSTGRES_PASSWORD` e `APP_DB_PASSWORD`: le password dei database. `POSTGRES_USER` è il
  superutente, che crea i database; i servizi invece si collegano con `APP_DB_USER`, un
  utente normale, perché il superutente ignorerebbe la Row-Level Security che separa i
  dati delle sedi.
- `JWT_SEGRETO`: firma i token del login. Deve essere lo stesso per i due servizi: utenti
  li firma, spedizioni li verifica.
- `CHIAVE_INTERNA`: protegge le chiamate `/interno` tra i due servizi, così nessun altro
  può fingersi uno dei due.

Tutte e due almeno 32 caratteri; nel file c'è il comando per generarle.

**Perché un file a parte:** il compose legge i valori da qui, quindi nel repository c'è
solo l'esempio senza password, e ognuno ha le sue.

### 2. Avvio

```bash
docker compose --env-file config/dev/dev.env up --build
```

`--build` costruisce le immagini dal codice attuale; `--env-file` passa la configurazione
del punto 1. Partono sei container:

| Container | Cosa fa |
| :-- | :-- |
| `gateway` | `http://localhost:8080`, l'unico indirizzo per l'app e per i test. Smista `/api` tra i due servizi e `/` al frontend con le stesse regole dell'Ingress (`config/dev/gateway.conf`) e chiude `/interno`, che da fuori non deve essere raggiungibile |
| `frontend` | l'app Flutter web compilata, la stessa immagine di TEST e PROD (`flutter_app/Dockerfile`): su `http://localhost:8080` dal gateway |
| `utenti` | microservizio utenti (`cmd/utenti`): login, utenti, clienti, sedi, motivi; database globale |
| `spedizioni` | microservizio spedizioni (`cmd/spedizioni`): spedizioni, indirizzi, note, storico, impostazioni, posizioni; database delle spedizioni |
| `db-globale`, `db-spedizioni` | PostgreSQL sulle porte 5432 e 5433 del PC |

Alla **prima** creazione i database caricano schema e dati di prova (`db/globale/` e
`db/spedizioni/`, con due sedi: Trento e Bolzano) e creano l'utente normale dei servizi
(`db/ruolo_applicazione.sh`). I dati restano nei volumi anche dopo un riavvio: per
ripartire da zero (per esempio dopo aver cambiato le password in `config/dev/dev.env`, che i
database già creati non vedono) si cancellano i volumi:

```bash
docker compose --env-file config/dev/dev.env down -v
```

Dopo una modifica al codice di un servizio basta ricostruire quello, senza toccare gli altri:

```bash
docker compose --env-file config/dev/dev.env up -d --build spedizioni
```

### 3. Prova

```bash
curl -H "X-Id-Operatore: 1" http://localhost:8080/api/spedizioni
```

In DEV si può chiamare l'API con un header `X-Id-Operatore`, `X-Id-Corriere`, `X-Id-Cliente`
o `X-Id-Amministratore` al posto del login: serve a provare in fretta un endpoint con un
certo ruolo. In TEST e PROD è spento (`IDENTITA_HEADER_SVILUPPO=disattiva`) e si entra solo
con il login. Gli utenti di prova (`operatore@veloce24.test`, `corriere@veloce24.test`,
`admin@veloce24.test`, ...) hanno tutti la password `PasswordProva1`.

Tutti gli endpoint sono nel contratto [`backend/api/openapi.yaml`](./backend/api/openapi.yaml);
[`docs/api.md`](./docs/api.md) descrive i quattro principali (login, creazione, dettaglio e
cambio di stato delle spedizioni) con i loro test. Tentativi massimi, giorni di visibilità
del cliente e intervallo della posizione li imposta l'amministratore con
`/api/impostazioni`, i motivi con `/api/impostazioni/motivi` (vedi `openapi.yaml`).

### 4. L'app Flutter

Il compose avvia solo backend e database; l'app si lancia a parte, così si ricarica a ogni
modifica senza ricostruire un'immagine:

```bash
cd flutter_app
flutter run -d chrome --web-port 5173 --dart-define=API_BASE=http://localhost:8080
```

La porta 5173 non è a caso: è quella di `CORS_ORIGIN` in `config/dev/dev.env`, l'unica
origine da cui il backend accetta le chiamate del browser. `API_BASE` dice all'app dove sta
l'API; in Kubernetes non serve, perché app e API stanno sullo stesso indirizzo.

### Dati dimostrativi (facoltativo)

Per avere più utenti e spedizioni in tutti gli stati ci sono `db/globale/seed_demo.sql` e
`db/spedizioni/seed_demo.sql`. Vanno caricati su database **vuoti**, subito dopo lo schema
e al posto dei dati di prova normali, perché contano sugli id che partono da 1: i comandi
sono in testa ai due file.

### Un secondo gruppo di sedi (facoltativo)

Le sedi sono divise in gruppi, ognuno con il suo database delle spedizioni (mappa sede →
database, [docs/microservizi.md](docs/microservizi.md)). Di solito in sviluppo basta il
gruppo 0; il gruppo 1 serve per provare il caso con più database. Il profilo `gruppo1` del
compose aggiunge un database delle spedizioni vuoto (`DATI=nessuno`, perché i dati di prova
appartengono alle sedi del gruppo 0) con `GRUPPO_SPEDIZIONI=1`, sulla porta 5434.

1. In `config/dev/dev.env` togliete il `#` davanti a `DATABASE_URL_1` e mettete la password di
   `APP_DB_PASSWORD`: è così che il servizio spedizioni sa che il gruppo 1 esiste.
2. Avviate con il profilo:

   ```bash
   docker compose --env-file config/dev/dev.env --profile gruppo1 up --build
   # nel log del servizio spedizioni: "database delle spedizioni: 2 gruppi"
   ```

3. L'amministratore crea una sede del gruppo 1 (`POST /api/sedi` con `"gruppo_spedizioni": 1`):
   le sue spedizioni hanno id da 1000000000001 in su, così dall'id si capisce in quale
   database sta. Nell'elenco delle spedizioni l'amministratore indica sempre la sede
   (`?id_sede=...`).

### Test

**Unit test**, senza database: controllano le regole (stati, permessi, validazioni) con
archivi finti al posto del database, quindi bastano Go e pochi secondi.

```bash
cd backend && go test ./...        # backend: unit test in backend/tests/unit
cd flutter_app && flutter test     # app: test in flutter_app/test/unit
```

**Test di integrazione**: chiamano l'API vera, attraverso il gateway su
`http://localhost:8080` come in Kubernetes dall'Ingress, e controllano anche quello che
finisce nei database (storico, Row-Level Security, privilegi). Richiedono il DEV avviato.
Scrivono nei database, quindi **mai** su quelli di TEST o PROD.

Le variabili dicono ai test dove trovare l'API e i database. Si usa il superutente
(`POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` di `config/dev/dev.env`) sulle porte del
PC, perché i test preparano i loro dati (nazioni, sedi, utenti) direttamente nel database,
cosa che l'utente dei servizi non può fare:

| Variabile | Obbligatoria | Valore |
| :-- | :-- | :-- |
| `TEST_API_URL` | no | predefinito `http://localhost:8080` |
| `TEST_DATABASE_URL` | sì | database globale: `postgres://<POSTGRES_USER>:<POSTGRES_PASSWORD>@localhost:5432/<POSTGRES_DB>?sslmode=disable` |
| `TEST_DATABASE_SPEDIZIONI_URL` | sì | database delle spedizioni: come sopra, porta 5433 |
| `TEST_DATABASE_SPEDIZIONI_URL_1` | no | database del gruppo 1 (profilo `gruppo1`): come sopra, porta 5434. Senza, il test delle sedi del gruppo 1 viene saltato |
| `TEST_APP_DB_USER` | no | utente dei servizi, predefinito `lastmile_app`: il test dei privilegi controlla che non possa fare più del necessario |

```bash
cd backend && go test -tags=integration -count=1 ./tests/integration
```

`-tags=integration` include i test di integrazione, che altrimenti `go test ./...` salta;
`-count=1` evita che Go riusi un risultato in cache, visto che i database cambiano. Su
Windows c'è `backend/tests/integration/avvia_test.ps1`, che controlla le variabili e lancia i test.

## TEST: Kubernetes

TEST è il cluster in cui si prova una versione prima di rilasciarla, costruito come PROD:
stessi manifest, stesse immagini con lo stesso tag, stesse repliche, namespace suo
(`lastmile-test`) e certificato Let's Encrypt. Cambiano solo la configurazione, i Secret e
i dati (di prova). I manifest comuni sono in `k8s/base/`; l'overlay `config/test/` aggiunge
namespace, ConfigMap di TEST e registry delle immagini.

Nel cluster girano i due microservizi e il frontend (2 repliche di utenti e del frontend,
3 delle spedizioni come in PROD: un Pod si può aggiornare o perdere senza fermare il
servizio), i Service e
l'Ingress su `lastmile.test`: `/api` diviso tra utenti e spedizioni, `/`
al frontend.

**I database non sono nel cluster.** Sono due PostgreSQL esterni (un servizio gestito come
Amazon RDS, Azure Database for PostgreSQL o Cloud SQL, oppure un server a parte), uno
globale e uno delle spedizioni. Dentro il cluster ogni database sarebbe un solo Pod con il
suo volume: se il Pod o il nodo cade il database si ferma, non c'è una copia pronta a
subentrare e i backup restano sullo stesso cluster. Un database esterno dà repliche,
failover e backup automatici, e nel cluster resta solo quello che si può ricreare.

### Cosa c'è nel cluster

| Parte | File | Come |
| :-- | :-- | :-- |
| Immagini | `backend/Dockerfile`, `flutter_app/Dockerfile` | le immagini costruite nel DEV, con il tag della versione (mai `latest`), e push sul registry di MicroK8s, `localhost:32000` (vedi "Immagini") |
| Deployment e Service | `k8s/base/deployment-utenti.yaml`, `deployment-spedizioni.yaml`, `deployment-frontend.yaml`; `k8s/base/service-utenti.yaml`, `service-spedizioni.yaml`, `service-frontend.yaml` | ogni Deployment dà ai suoi Pod la label `app: <nome>` e la usa in `selector.matchLabels`; il Service con lo stesso `selector` manda il traffico a quei Pod |
| Configurazione | `config/test/configmap-test.yaml` (ConfigMap `backend-config`), `config/test/secret-example-test.yaml` (i Secret, solo come esempio con valori finti) | i parametri nella ConfigMap, le credenziali nei Secret; i Deployment dei due servizi li leggono con `envFrom` |
| Ingress | `k8s/base/ingress.yaml` | un solo host, `lastmile.test`: i percorsi `/api/...` ai due servizi, `/` al frontend |

`config/test/kustomization.yaml` prende i manifest elencati in `k8s/base/kustomization.yaml`
e aggiunge la ConfigMap e il tag delle immagini, così `kubectl apply -k config/test` applica
tutto insieme.

### Una volta sola, per preparare il cluster

1. **Ingress controller** (ingress-nginx; su MicroK8s `microk8s enable ingress`).
   L'Ingress del repository contiene solo le regole: senza un controller che le applica
   nessuna richiesta arriva ai servizi.
2. **DNS.** Il dominio di TEST deve avere un record pubblico verso l'indirizzo del
   controller, raggiungibile da Internet sulla porta 80. Serve al browser per trovare il
   sito e a Let's Encrypt per verificare che il dominio sia nostro prima di dare il
   certificato. Oggi `lastmile.test` è un segnaposto: il dominio vero va in
   `k8s/base/ingress.yaml` e `config/test/configmap-test.yaml`.
3. **cert-manager e l'emittente Let's Encrypt**, una volta per cluster (vale anche per PROD,
   se sta sullo stesso cluster):

   ```bash
   kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.16.2/cert-manager.yaml
   kubectl apply -f k8s/letsencrypt.yaml
   ```

   cert-manager chiede il certificato, lo mette nel Secret `lastmile-tls` e lo rinnova da
   solo prima che scada (dura 90 giorni): nessuno deve maneggiare chiavi private.
4. **I due database esterni.**

   a) Create due database PostgreSQL 16 vuoti, `lastmile` sul server globale e `lastmile`
   su quello delle spedizioni (possono anche essere lo stesso server, con due nomi
   diversi). Tre impostazioni sul servizio, e perché:
   - accesso consentito **solo dai nodi del cluster** sulla porta 5432 (firewall o security
     group): sono gli unici che devono collegarsi;
   - **connessione cifrata** (`sslmode=require`): il traffico esce dal cluster;
   - **backup automatici** attivi.

   b) Preparate ognuno con `db/inizializza.sh`: crea lo schema, carica i dati di prova
   (`DATI=prova`, solo in TEST) e crea l'utente normale con cui si collegano i servizi,
   con i permessi minimi. È lo stesso lavoro che nel DEV fanno da sole le immagini dei
   database. Con Docker, dalla radice del repository, da un computer che raggiunge i
   database:

   ```bash
   docker run --rm -it -v "$PWD/db:/db:ro" \
     -e PGHOST=<host-db-globale> -e PGUSER=<amministratore> -e PGDATABASE=lastmile -e PGSSLMODE=require \
     -e PARTE=globale -e DATI=prova \
     -e APP_DB_USER=lastmile_app -e APP_DB_PASSWORD=<password-app> \
     postgres:16-alpine sh /db/inizializza.sh
   ```

   e di nuovo con `PGHOST=<host-db-spedizioni>` e `PARTE=spedizioni`.
   - `<amministratore>` è l'utente amministratore del servizio del database: lo script
     chiede la sua password a terminale, e non serve che sia un superutente;
   - `<password-app>` la scegliete voi (generatela come al punto 5): è la password
     dell'utente dei servizi, e va nei `DATABASE_URL` del punto 5;
   - perché un utente a parte: l'amministratore è proprietario delle tabelle e ignorerebbe
     la Row-Level Security che separa i dati delle sedi;
   - lo script rifiuta un database che ha già delle tabelle, così non si rischia di
     caricare i dati di prova in un database vero.

   Dettagli (database raggiungibile solo dal cluster, gruppi di sedi in più):
   [docs/deploy-kubernetes.md](docs/deploy-kubernetes.md#database-esterni).
5. **Secret.** I Pod leggono chiavi e indirizzi dei database da tre Secret che i manifest
   si aspettano di trovare già nel cluster. Non sono nel repository, perché chi legge il
   repository non deve poter entrare nel sistema, quindi li crea a mano chi gestisce il
   cluster, **prima** del `kubectl apply -k`: senza, i Pod restano in
   `CreateContainerConfigError`.

   | Secret | Chi lo usa | Chiavi |
   | :-- | :-- | :-- |
   | `backend-comune-secret` | tutti e due i servizi | `JWT_SEGRETO`, `CHIAVE_INTERNA` (uguali per i due, come in DEV) |
   | `utenti-secret` | servizio utenti | `DATABASE_URL` del database globale esterno |
   | `spedizioni-secret` | servizio spedizioni | `DATABASE_URL` del database delle spedizioni esterno (gruppo 0) |

   a) Generate due chiavi casuali, una alla volta:

   ```bash
   openssl rand -hex 32                                                     # bash
   -join ((48..57) + (97..122) | Get-Random -Count 36 | % {[char]$_})       # PowerShell
   ```

   b) Create i Secret, mettendo i valori al posto di `<...>`. Nei `DATABASE_URL` vanno
   l'host dei database esterni e l'utente dei servizi con la password scelta al punto 4
   (`lastmile_app`, `<password-app>`); le credenziali dell'amministratore dei database non
   entrano nel cluster.

   ```bash
   kubectl apply -f config/test/namespace.yaml
   kubectl config set-context --current --namespace=lastmile-test   # da qui i comandi senza -n sono di TEST
   kubectl create secret generic backend-comune-secret \
     --from-literal=JWT_SEGRETO=<chiave-1> --from-literal=CHIAVE_INTERNA=<chiave-2>
   kubectl create secret generic utenti-secret \
     --from-literal=DATABASE_URL="postgres://lastmile_app:<password-app>@<host-db-globale>:5432/lastmile?sslmode=require"
   kubectl create secret generic spedizioni-secret \
     --from-literal=DATABASE_URL="postgres://lastmile_app:<password-app>@<host-db-spedizioni>:5432/lastmile?sslmode=require"
   ```

   In PowerShell si scrivono uguali, con il backtick `` ` `` al posto di `\` a fine riga.

   c) Controllate che ci siano tutti e tre:

   ```bash
   kubectl get secret backend-comune-secret utenti-secret spedizioni-secret
   ```

   Il file `config/test/secret-example-test.yaml` mostra le stesse chiavi con valori finti; non
   va applicato.

### Immagini

Kubernetes non costruisce le immagini: le prende dal registry indicato nei manifest.
Nel cluster ne servono tre, da `backend/Dockerfile` (`SERVIZIO=utenti|spedizioni`) e
`flutter_app/Dockerfile`, sempre con un tag di versione e mai `latest`, così si sa sempre
cosa gira e si può tornare alla versione precedente (`db/Dockerfile` serve solo al DEV).

Le immagini si costruiscono una volta sola, nel DEV, con `docker compose build`: lo stesso
Dockerfile e lo stesso tag (la versione) in DEV, TEST e PROD. Per TEST e PROD non si
ricostruiscono: si copiano nel registry del cluster con lo stesso tag, e cambiano solo la
configurazione e i Secret. Su MicroK8s si attivano una volta gli addon (DNS del cluster,
Ingress controller e registry su `localhost:32000`), poi:

```bash
microk8s enable dns ingress registry

# una sola build, nel DEV: le tre immagini con il tag della versione
docker compose --env-file config/dev/dev.env build utenti spedizioni frontend
# le stesse immagini, con lo stesso tag, nel registry del cluster di TEST
for i in utenti:2.5.0 spedizioni:2.5.0 frontend:1.6.0; do
  docker tag lastmile/$i localhost:32000/lastmile/$i
done

docker push localhost:32000/lastmile/utenti:2.5.0
docker push localhost:32000/lastmile/spedizioni:2.5.0
docker push localhost:32000/lastmile/frontend:1.6.0
```

Una versione nuova ha un tag nuovo, da scrivere in `docker-compose.yml` e negli `images` di
`config/test/kustomization.yaml` e `config/prod/kustomization.yaml`. Su Docker
Desktop e minikube le immagini si portano nel cluster in un altro modo:
[docs/deploy-kubernetes.md](docs/deploy-kubernetes.md#portare-le-immagini-nel-cluster).

### Avvio e verifica

```bash
kubectl apply -k config/test
kubectl get pods          # 7 Pod Running e READY 1/1: 2 utenti, 3 spedizioni, 2 frontend
kubectl get svc           # utenti-svc, spedizioni-svc, frontend-svc
kubectl get ingress       # lastmile-ingress, con l'host e l'indirizzo del controller
kubectl logs deploy/utenti -c utenti          # "collegamento a PostgreSQL riuscito", "servizio utenti avviato su 0.0.0.0:8080"
kubectl logs deploy/spedizioni -c spedizioni  # lo stesso per spedizioni, più il numero di gruppi di database
kubectl get certificate   # lastmile-tls READY True dopo qualche minuto
```

Che i Pod siano `Running` non basta: va visto che l'applicazione risponde, passando
dall'Ingress come il browser, con il certificato di Let's Encrypt verificato come fa il
browser: niente `-k` e niente eccezioni, in TEST come in PROD (in PowerShell si scrive
`curl.exe`):

```bash
curl -s -o /dev/null -w "%{http_code}\n" https://lastmile.test/      # 200: la pagina dell'app
curl -s https://lastmile.test/api/motivi                              # 401 JSON: risponde il backend, non nginx
```

Finché il dominio è il segnaposto `.example`, Let's Encrypt non può dare il certificato:
i due servizi si verificano senza Ingress, con i port-forward di
[docs/deploy-kubernetes.md](docs/deploy-kubernetes.md#verificare-i-due-servizi-senza-ingress).

Ogni Pod dei servizi parte solo quando il suo database esterno risponde (un initContainer
lo aspetta): se resta in `Init:0/1`, il database non è raggiungibile dal cluster
(`kubectl logs <pod> -c aspetta-db`). Se un Pod resta in `CrashLoopBackOff` non va
cancellato per riprovare: il motivo è nel log del tentativo fallito,
`kubectl logs <pod> --previous`, e negli eventi, `kubectl describe pod <pod>`. Di solito è
una variabile mancante o una password sbagliata nel `DATABASE_URL`
([docs/deploy-kubernetes.md](docs/deploy-kubernetes.md#diagnosi)).

Poi `https://lastmile.test` apre il login senza avvisi del browser
(`operatore@veloce24.test`, password `PasswordProva1`), e `/api/motivi` senza token
risponde 401 (gli header `X-Id-*` sono spenti).

Rilascio di una versione nuova, rollback e checklist: [docs/deployment.md](docs/deployment.md).

## PROD

PROD usa gli stessi manifest e le stesse immagini di TEST, con lo stesso tag; l'overlay
`config/prod/` cambia solo i valori: namespace `lastmile-prod`, ConfigMap di PROD
(`configmap-prod.yaml`), dominio del cliente e registry di produzione. Anche qui i database sono
esterni, **separati da quelli di TEST**.

I passi sono quelli di TEST, con queste differenze:

- i database si preparano con `DATI=nessuno`: solo lo schema, perché gli utenti di prova
  hanno una password che tutti conoscono;
- i backup automatici del servizio del database devono tenere almeno 14 giorni e
  permettere il ripristino a un momento preciso: sono gli unici backup, il cluster non ne
  fa;
- i Secret si creano con `-n lastmile-prod` e con valori **nuovi**, mai quelli di TEST
  (le chiavi sono in `config/prod/secret-example-prod.yaml`, con valori finti);
- si rilasciano solo immagini già provate in TEST;
- dopo il primo `kubectl apply -k config/prod` si crea il primo amministratore sul database
  globale, con `db/globale/primo_amministratore.sql` (chiede i dati a terminale, così la
  password non finisce in un file):

  ```bash
  docker run --rm -it -v "$PWD/db:/db:ro" \
    -e PGHOST=<host-db-globale> -e PGUSER=<amministratore> -e PGDATABASE=lastmile -e PGSSLMODE=require \
    postgres:16-alpine psql -f /db/globale/primo_amministratore.sql
  ```

  Da lì l'amministratore crea dall'app sedi, operatori e corrieri.

Prima del primo rilascio vanno decisi il dominio del cliente, il registry delle immagini,
il servizio che ospita i database e l'email per gli avvisi di Let's Encrypt. Procedura
completa, backup e ripristino: [docs/deployment.md](docs/deployment.md#prod).

## Struttura del repository

```
.
├── README.md                questo file
├── CONTRIBUTING.md          branch, commit, review e Definition of Done
├── .env.example             elenco di tutte le variabili, senza valori veri
├── backend/
│   ├── api/openapi.yaml     contratto delle API
│   ├── cmd/utenti/          microservizio utenti (database globale)
│   ├── cmd/spedizioni/      microservizio spedizioni (database delle spedizioni)
│   ├── internal/
│   │   ├── spedizioni/      handler, regole (servizio) e SQL (repository) delle spedizioni
│   │   ├── anagrafiche/     utenti, clienti, sedi
│   │   ├── autenticazione/  login, token, recupero della password
│   │   ├── sessioni/        sessioni aperte e revoche
│   │   ├── configurazione/  impostazioni dell'amministratore
│   │   ├── motivi/          motivi di tentativi falliti, annullamenti e perdite
│   │   ├── posizioni/       posizione dei corrieri
│   │   ├── indirizzo/       controllo dei dati di un indirizzo
│   │   ├── interno/         contratto tra i due servizi (rotte /interno)
│   │   ├── identita/        chi chiama e con quale ruolo
│   │   ├── idempotenza/     gestione di Idempotency-Key
│   │   ├── audit/           log delle operazioni, senza dati sensibili
│   │   ├── httpx/           rotte, JSON, errori
│   │   ├── errori/          tipi di errore del dominio
│   │   ├── database/        connessione a PostgreSQL e gruppi di database
│   │   ├── avvio/           configurazione e avvio dei servizi
│   │   └── server/          collegamento dei componenti, smistamento dei percorsi
│   ├── tests/               unit/ e integration/ (avvia_test.ps1 su Windows)
│   └── Dockerfile           immagine di uno dei due servizi (SERVIZIO=utenti|spedizioni)
├── db/
│   ├── globale/             schema, dati di prova e dimostrativi, primo_amministratore.sql
│   ├── spedizioni/          schema (vincoli, trigger dello storico, RLS), dati di prova e dimostrativi
│   ├── inizializza.sh       prepara un database esterno (TEST e PROD): schema, dati di prova, utente dei servizi
│   ├── ruolo_applicazione.sh     crea l'utente normale dei servizi al primo avvio (DEV)
│   ├── privilegi_applicazione.sql permessi minimi di quell'utente
│   ├── gruppo_spedizioni.sh      gruppo di sedi del database delle spedizioni
│   └── Dockerfile           immagine di uno dei due database per il DEV (PARTE=globale|spedizioni, DATI=prova|nessuno)
├── docker-compose.yml       ambiente DEV (servizi, database, gateway)
├── config/                  la configurazione di ogni ambiente
│   ├── dev/                 DEV: dev.env.example (configurazione e segreti, solo esempio; dev.env locale
│   │                        ignorato da git) e gateway.conf (gateway del compose: smista /api come l'Ingress)
│   ├── test/                TEST: overlay kustomize (namespace, registry), ConfigMap, Secret di esempio
│   └── prod/                PROD: overlay kustomize (namespace, registry, dominio), ConfigMap, Secret di esempio
├── docs/
│   ├── requirements.md      requisiti
│   ├── use-cases.md         attori e casi d'uso
│   ├── architecture-v1.md   componenti e diagramma
│   ├── microservizi.md      i due servizi, i due database e il contratto interno
│   ├── configuration.md     variabili di configurazione, default e valori per ambiente
│   ├── deploy-kubernetes.md deploy nel cluster
│   ├── deployment.md        rilascio, rollback, HTTPS, checklist e PROD
│   ├── security-review.md   revisione di sicurezza
│   ├── data-model.md        modello dati
│   ├── domande-cliente.md   domande, risposte del cliente e decisioni
│   ├── backlog.md           backlog
│   └── api.md               i quattro endpoint principali e i loro test
├── flutter_app/             app Flutter (operatori, corrieri, amministratore) e il suo Dockerfile
└── k8s/
    ├── base/                manifest comuni a TEST e PROD: servizi, frontend, Ingress
    └── letsencrypt.yaml     emittente Let's Encrypt di cert-manager, una volta per cluster
```

## Stato del progetto

- **Fatto:** backend delle spedizioni, cioè creazione, modifica, assegnazione, tentativi, cambi di stato, note, elenco con filtri, dettaglio e storico. Login, gestione utenti, configurazioni dell'amministratore, posizione del corriere (RF16). **Sedi per città** (v0.40): ogni sede ha i suoi operatori, corrieri, spedizioni e impostazioni; Row-Level Security nel database; idempotenza salvata nel database; chiavi BIGINT. App Flutter per operatori, corrieri e amministratore. Test unitari e di integrazione. Manifest Kubernetes. **Due microservizi con due database** (utenti/globale e spedizioni), deployati su Kubernetes. **Mappa sede → database** (v0.46): le sedi divise in gruppi, ognuno con il suo database delle spedizioni; l'amministratore vede l'elenco delle spedizioni una sede alla volta.
- **Da fare:**
  - suggerimenti AI (RF18, RF19);
  - area del cliente destinatario nell'app.

## Come contribuire

Branch strategy, convenzioni di commit e Definition of Done sono in [`CONTRIBUTING.md`](./CONTRIBUTING.md): leggetelo prima di aprire il primo branch.
