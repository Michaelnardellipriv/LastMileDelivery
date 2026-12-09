# LastMileDelivery

|  |  |
| :---- | :---- |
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
- l'amministratore gestisce creazione e disattivazione utenti e impostazioni per sede.

Ogni cambio di stato e ogni modifica sulle spedizioni restano nello storico delle spedizioni, con autore, data, valore precedente e valore nuovo.

ulteriori dettagli si trovano in docs/requirements.md

## Stack e Requisiti di versione per tutti gli ambienti

```
Backend:   Go 1.26 (net/http, pgx v5), due microservizi: utenti e spedizioni
Frontend:  Flutter web 3.27.0 con Dart 3.6.0 (operatori, corrieri, amministratore, destinatari)
Database:  PostgreSQL 16: globale, e spedizioni (uno per gruppo di sedi)
Deploy:    Docker Docker 29.9.3 e Compose v5.7.0, Kubernetes 1.28 ingress-nginx controller v1.12.1

```

Il servizio **utenti** (database globale) fa il login e gestisce utenti, clienti, sedi indirizzi e motivi; il servizio **spedizioni** (database delle spedizioni) gestisce spedizioni, note, storico, impostazioni delle sedi e posizione dei corrieri. Si parlano solo con le rotte `/interno`. Le sedi fanno parte di gruppi, ognuno con il suo database delle spedizioni; 

## Come si esegue   Ambiente di DEV

**Serve:** Docker Desktop (o Docker con il plugin compose) cone le versioni Docker 29.9.3 e Compose v5.7.0. Go 1.26 serve solo per lanciare i test, Flutter solo per l'app con versione 3.27.0 con Dart 3.6.0 .

### 1\. Configurazione locale (solo la prima volta)

```sh
cp config/dev/dev.env.example config/dev/dev.env              # bash
Copy-Item config/dev/dev.env.example config/dev/dev.env       # PowerShell
```

Aprite `config/dev/dev.env` e compilate i valori vuoti (le istruzioni sono nel file):

- `POSTGRES_PASSWORD` e `APP_DB_PASSWORD`: le password dei database. `POSTGRES_USER` è il superutente, che crea i database; i servizi invece si collegano con `APP_DB_USER`, un utente normale, perché il superutente ignorerebbe la Row-Level Security che separa i dati delle sedi.  
- `JWT_SEGRETO`: firma i token del login. Deve essere lo stesso per i due servizi: utenti li firma, spedizioni li verifica.  
- `CHIAVE_INTERNA`: protegge le chiamate `/interno` tra i due servizi, così nessun altro può fingersi uno dei due.

Tutte e due almeno 32 caratteri; nel file c'è il comando per generarle.

### 2\. Avvio

```sh
docker compose --env-file config/dev/dev.env up --build
```

`--build` costruisce le immagini dal codice attuale; `--env-file` passa la configurazione del punto 1\. Partono sei container: i due database, i servizi `utenti` e `spedizioni`, il `frontend` e il `gateway` su `http://localhost:8080`, che smista `/api` tra i due servizi (sette con `--profile gruppo1`, che aggiunge il database di un secondo gruppo di sedi).

3\. Test

```sh
curl -H "X-Id-Operatore: 1" http://localhost:8080/api/spedizioni
```

In DEV si può chiamare l'API con un header `X-Id-Operatore`, `X-Id-Corriere`, `X-Id-Cliente` o `X-Id-Amministratore` al posto del login: serve a provare in fretta un endpoint con un certo ruolo. In TEST e PROD è spento.

Gli utenti di prova da usare nel login sono (`operatore@veloce24.test`, `corriere@veloce24.test`, `admin@veloce24.test`, `destinatario@veloce24.test`) hanno tutti la password `PasswordProva1`.

4\. L'app Flutter  
Il compose avvia anche il frontend già compilato; per sviluppare l'app la si lancia a parte, così si ricarica a ogni modifica senza ricostruire un'immagine:

```sh
cd flutter_app
flutter run -d chrome --web-port 5173 --dart-define=API_BASE=http://localhost:8080
```

La porta 5173 non è a caso: è quella di `CORS_ORIGIN` in `config/dev/dev.env`, l'unica origine da cui il backend accetta le chiamate del browser. `API_BASE` dice all'app dove sta l'API; in Kubernetes non serve, perché app e API stanno sullo stesso indirizzo.

## Ambiente di TEST e PROD

Istruzioni per installare TEST e PROD da zero, così come sono pensati nel repository:

- **servizi e frontend** girano in un cluster Kubernetes;  
- **i database** sono PostgreSQL **fuori dal cluster**, preparati con `db/inizializza.sh`;  
- **l'HTTPS** usa certificati Let's Encrypt, chiesti e rinnovati da cert-manager.

|  | TEST | TEST sul proprio PC | PROD |
| :---- | :---- | :---- | :---- |
| Dove gira | server Linux con MicroK8s | Kubernetes di Docker Desktop (Windows) | cluster di produzione |
| Namespace | `lastmile-test` | `lastmile-test` | `lastmile-prod` |
| Database | PostgreSQL esterni (servizio gestito) | due container Docker fuori dal cluster | PostgreSQL esterni, separati da TEST |
| Dati | di prova (`DATI=prova`) | di prova | solo lo schema (`DATI=nessuno`) |
| Indirizzo | `https://test.<tuo-dominio>` | `https://lastmile.test` (file hosts) | `https://<dominio-del-cliente>` |
| Certificato | Let's Encrypt | auto-firmato (avviso del browser) | Let's Encrypt |
| Immagini | registry di MicroK8s `localhost:32000` | caricate a mano nel nodo | registry di produzione |

Utenti di prova (solo TEST): `operatore@veloce24.test`, `corriere@veloce24.test`, `admin@veloce24.test`, ..., tutti con password `PasswordProva1`.

---

## TEST su un server

I comandi si eseguono **sul server**, in bash, dalla radice del repository se non è indicato altro.

### Cosa serve prima

| Cosa | Perché |
| :---- | :---- |
| **Server Linux** (per esempio Ubuntu 22.04 o 24.04) con IP pubblico, almeno 2 CPU e 4 GB di RAM, **porte 80 e 443 aperte** da Internet | ci gira il cluster; Let's Encrypt lo raggiunge sulla 80, il browser sulla 443 |
| **Un dominio** su cui puoi aggiungere record DNS (per esempio `test.tuodominio.it`) | serve al browser e a Let's Encrypt; `lastmile.test` è solo un segnaposto |
| **Due PostgreSQL 16 esterni** (servizio gestito come Azure Database for PostgreSQL, Amazon RDS o Cloud SQL, oppure un server con due database) | i database stanno fuori dal cluster |
| **Un'email del team** | Let's Encrypt la usa per gli avvisi sui certificati |
| Sul tuo PC: un client **SSH** e un browser | tutto il resto si fa sul server |

Go, Flutter e Node non servono: le immagini si compilano dentro Docker.

### 1\. Preparare il server

```sh
sudo apt update && sudo apt install -y docker.io git
sudo snap install microk8s --classic
sudo usermod -aG microk8s,docker $USER
newgrp microk8s        # oppure esci e rientra nella sessione SSH
microk8s status --wait-ready
microk8s enable dns ingress registry
sudo snap alias microk8s.kubectl kubectl
```

- `dns`: i servizi si trovano per nome (`utenti-svc`, `spedizioni-svc`).  
- `ingress`: il controller che applica le regole dell'Ingress, sulle porte 80 e 443 del server.  
- `registry`: il registry su `localhost:32000`, da cui il cluster prende le immagini.

Controlla la classe dell'Ingress:

```sh
kubectl get ingressclass
```

I manifest usano la classe `nginx`. Se c'è solo `public`, sostituisci `ingressClassName: nginx` con `ingressClassName: public` in `k8s/base/ingress.yaml` e in `k8s/letsencrypt.yaml`: altrimenti l'Ingress viene ignorato e il certificato non arriva.

### 2\. Scaricare il repository

```sh
git clone <indirizzo-del-repository>
cd LastMileDelivery
```

### 3\. Dominio ed email

```sh
sed -i 's/lastmile\.test/test.tuodominio.it/g' k8s/base/ingress.yaml config/test/configmap-test.yaml
sed -i 's/ops@veloce24\.example/email-del-team@tuodominio.it/' k8s/letsencrypt.yaml
grep -n "tuodominio" k8s/base/ingress.yaml config/test/configmap-test.yaml k8s/letsencrypt.yaml
```

Il dominio compare in quattro punti, che devono coincidere:

- in `ingress.yaml`: l'host della regola e quello del certificato;  
- in `configmap-test.yaml`: `CORS_ORIGIN` e `LINK_RECUPERO_PASSWORD`.

### 4\. DNS

Nel pannello del dominio crea un **record A** da `test.tuodominio.it` all'IP pubblico del server. Poi verifica:

```sh
nslookup test.tuodominio.it      # deve rispondere con l'IP del server
```

### 5\. cert-manager e l'emittente Let's Encrypt

```sh
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.16.2/cert-manager.yaml
kubectl -n cert-manager rollout status deploy/cert-manager-webhook   # aspetta che sia pronto
kubectl apply -f k8s/letsencrypt.yaml
kubectl get clusterissuer letsencrypt                                # READY True
```

cert-manager chiede il certificato per il dominio, lo mette nel Secret `lastmile-tls` e lo rinnova da solo. Il webhook va aspettato: se non è pronto, il secondo `apply` fallisce.

### 6\. I due database esterni

**a) Crearli**, dalla console del servizio:

1. un server **PostgreSQL 16**, con nome utente e password dell'amministratore;  
2. in rete o firewall, accesso sulla porta 5432 **solo dall'IP pubblico del server**: i Pod escono da lì e nessun altro deve potersi collegare;  
3. SSL obbligatorio attivo;  
4. backup automatici attivi;  
5. il database `lastmile`.

Poi lo stesso per il database delle spedizioni: un secondo server, oppure sullo stesso server un database con un altro nome (per esempio `lastmile_spedizioni`). Annota i due host ("server name" o "endpoint" nella console).

Verifica dal server che siano raggiungibili:

```sh
docker run --rm postgres:16-alpine pg_isready -h <host-db-globale> -p 5432
docker run --rm postgres:16-alpine pg_isready -h <host-db-spedizioni> -p 5432
```

**b) Inizializzarli.** `db/inizializza.sh` crea lo schema, carica i dati di prova e crea l'utente normale con cui si collegano i servizi, con i permessi minimi. Genera prima la password di quell'utente e tienila nella sessione: serve anche al passo 7\.

```sh
APP_PW=$(openssl rand -hex 24)

docker run --rm -it -v "$PWD/db:/db:ro" \
  -e PGHOST=<host-db-globale> -e PGUSER=<amministratore> -e PGDATABASE=lastmile -e PGSSLMODE=require \
  -e PARTE=globale -e DATI=prova \
  -e APP_DB_USER=lastmile_app -e APP_DB_PASSWORD="$APP_PW" \
  postgres:16-alpine sh /db/inizializza.sh

docker run --rm -it -v "$PWD/db:/db:ro" \
  -e PGHOST=<host-db-spedizioni> -e PGUSER=<amministratore> -e PGDATABASE=lastmile -e PGSSLMODE=require \
  -e PARTE=spedizioni -e DATI=prova \
  -e APP_DB_USER=lastmile_app -e APP_DB_PASSWORD="$APP_PW" \
  postgres:16-alpine sh /db/inizializza.sh
```

- Lo script chiede a terminale la password dell'amministratore, che così non resta nella cronologia. Alla fine stampa `fatto: DATABASE_URL=...`.  
- Non serve che l'amministratore sia un superutente.  
- Se i due database stanno sullo stesso server, al secondo giro l'utente `lastmile_app` esiste già: lo script lo riusa e la password resta la stessa.  
- Se il secondo database ha un altro nome, mettilo in `PGDATABASE` e nel suo `DATABASE_URL` al passo 7\.  
- Lo script rifiuta un database che ha già delle tabelle.

**Perché un utente a parte:** l'amministratore è proprietario delle tabelle e ignorerebbe la Row-Level Security che separa i dati delle sedi.

### 7\. I Secret

Nella **stessa sessione** del passo 6 (serve `$APP_PW`):

```sh
kubectl create namespace lastmile-test
JWT=$(openssl rand -hex 32); INT=$(openssl rand -hex 32)

kubectl -n lastmile-test create secret generic backend-comune-secret \
  --from-literal=JWT_SEGRETO="$JWT" --from-literal=CHIAVE_INTERNA="$INT"
kubectl -n lastmile-test create secret generic utenti-secret \
  --from-literal=DATABASE_URL="postgres://lastmile_app:$APP_PW@<host-db-globale>:5432/lastmile?sslmode=require"
kubectl -n lastmile-test create secret generic spedizioni-secret \
  --from-literal=DATABASE_URL="postgres://lastmile_app:$APP_PW@<host-db-spedizioni>:5432/lastmile?sslmode=require"

kubectl -n lastmile-test get secret backend-comune-secret utenti-secret spedizioni-secret
unset APP_PW JWT INT
```

| Secret | Chi lo usa | Contenuto |
| :---- | :---- | :---- |
| `backend-comune-secret` | i due servizi | `JWT_SEGRETO` (utenti firma i token, spedizioni li verifica), `CHIAVE_INTERNA` (protegge le chiamate `/interno` tra i due) |
| `utenti-secret` | servizio utenti | `DATABASE_URL` del database globale |
| `spedizioni-secret` | servizio spedizioni | `DATABASE_URL` del database delle spedizioni |

I valori sono generati sul momento: non finiscono in un file né nel repository. Le credenziali dell'amministratore dei database non entrano nel cluster.

### 8\. Le immagini

Con gli stessi tag scritti nei manifest:

```sh
docker build --build-arg SERVIZIO=utenti     -t localhost:32000/lastmile/utenti:2.5.0     backend
docker build --build-arg SERVIZIO=spedizioni -t localhost:32000/lastmile/spedizioni:2.5.1 backend
docker build -t localhost:32000/lastmile/frontend:1.6.0 flutter_app      # qualche minuto: compila Flutter
for i in utenti:2.5.0 spedizioni:2.5.1 frontend:1.6.0; do docker push localhost:32000/lastmile/$i; done
```

### 9\. Avvio

```sh
kubectl apply -k config/test
kubectl -n lastmile-test get pods -w          # 7 Pod Running e READY 1/1 (Ctrl+C per uscire)
kubectl -n lastmile-test get certificate      # lastmile-tls READY True dopo qualche minuto
```

Ogni Pod dei servizi parte solo quando il suo database risponde: un initContainer (`aspetta-db`) lo aspetta.

### 10\. Verifica

- `https://test.tuodominio.it` apre il login senza avvisi del browser;  
    
- con `operatore@veloce24.test` / `PasswordProva1` si carica l'elenco delle spedizioni;  
    
- da terminale:

```sh
curl -s -o /dev/null -w "%{http_code}\n" https://test.tuodominio.it/api/motivi   # 401: arriva al backend
curl -s -o /dev/null -w "%{http_code}\n" http://test.tuodominio.it/              # 308: rimanda a https
```

---

## TEST sul proprio PC (Windows, Docker Desktop)

Stessi manifest di TEST, tutto sul portatile, per provare il deploy senza server, dominio né servizio di database. Cambiano tre cose:

- **i database** sono due container Docker, fuori dal cluster ma sulla stessa rete Docker del suo nodo (`kind`);  
- **il nome** `lastmile.test` punta al PC con il file hosts;  
- **il certificato** è auto-firmato: Let's Encrypt non può verificare un nome che esiste solo sul tuo PC, quindi il browser mostra un avviso da accettare. cert-manager non serve.

I comandi sono per **PowerShell**, dalla radice del repository.

### Cosa serve prima

| Cosa | Perché |
| :---- | :---- |
| **Docker Desktop** con almeno 4 GB di memoria (Settings → Resources) | container dei database, build delle immagini e cluster |
| **Kubernetes di Docker Desktop** attivo: Settings → Kubernetes → *Enable Kubernetes*, metodo **kind** | il cluster. I comandi per caricare le immagini (passo 6\) sono per kind |
| **kubectl** (arriva con Docker Desktop) con contesto `docker-desktop` | per parlare con il cluster |
| **Git for Windows** | per scaricare il repository; contiene anche `openssl.exe`, usato per il certificato |
| Il repository scaricato |  |

Prima di tutto:

```
kubectl config use-context docker-desktop
```

```
docker network ls --filter name=kind
```

Il secondo comando deve mostrare la rete `kind`: è quella del nodo del cluster.

Una funzione per generare valori casuali, da incollare una volta nella sessione:

```
function New-Casuale([int]$n = 32) { $b = New-Object byte[] $n; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); ($b | ForEach-Object { $_.ToString('x2') }) -join '' }
```

### 1\. Ingress controller

```
kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.12.1/deploy/static/provider/cloud/deploy.yaml
```

```
kubectl -n ingress-nginx rollout status deploy/ingress-nginx-controller
```

Docker Desktop pubblica il controller su `localhost`, porte 80 e 443\.

### 2\. Il nome nel file hosts

In un PowerShell **aperto come amministratore**:

```
Add-Content -Path C:\Windows\System32\drivers\etc\hosts -Value "127.0.0.1 lastmile.test"
```

L'Ingress risponde solo per il nome scritto nella sua regola: così il browser lo manda al tuo PC.

### 3\. I due database, fuori dal cluster

```
$ADMIN_PW = New-Casuale 24
docker run -d --name lastmile-test-db-globale --network kind --restart unless-stopped `
  -e POSTGRES_USER=lastmile_admin -e POSTGRES_PASSWORD=$ADMIN_PW -e POSTGRES_DB=lastmile postgres:16-alpine
docker run -d --name lastmile-test-db-spedizioni --network kind --restart unless-stopped `
  -e POSTGRES_USER=lastmile_admin -e POSTGRES_PASSWORD=$ADMIN_PW -e POSTGRES_DB=lastmile postgres:16-alpine
docker exec lastmile-test-db-globale pg_isready -U lastmile_admin
docker exec lastmile-test-db-spedizioni pg_isready -U lastmile_admin
```

- `--network kind`: i Pod del cluster raggiungono i database per nome (`lastmile-test-db-globale`, `lastmile-test-db-spedizioni`).  
- `POSTGRES_DB=lastmile` crea già il database vuoto.  
- Se `pg_isready` dice "no response", aspetta qualche secondo e riprova.

### 4\. Inizializzare i database

```
$APP_PW = New-Casuale 24
foreach ($parte in "globale", "spedizioni") {
  docker run --rm --network kind -v "${PWD}\db:/db:ro" `
    -e PGHOST="lastmile-test-db-$parte" -e PGUSER=lastmile_admin -e PGPASSWORD=$ADMIN_PW `
    -e PGDATABASE=lastmile -e PGSSLMODE=disable -e PARTE=$parte -e DATI=prova `
    -e APP_DB_USER=lastmile_app -e APP_DB_PASSWORD=$APP_PW `
    postgres:16-alpine sh /db/inizializza.sh
}
```

`PGSSLMODE=disable` perché questi container non hanno un certificato; sui database veri è `require`. Se lo script si ferma con `sh: ... not found` o `set: illegal option`, il file ha i fine riga di Windows: il repository lo tiene in LF con `.gitattributes`, quindi riscaricalo dopo che quel file è stato committato.

### 5\. Secret e certificato

```
kubectl create namespace lastmile-test
kubectl -n lastmile-test create secret generic backend-comune-secret --from-literal=JWT_SEGRETO=$(New-Casuale) --from-literal=CHIAVE_INTERNA=$(New-Casuale)
kubectl -n lastmile-test create secret generic utenti-secret --from-literal=DATABASE_URL="postgres://lastmile_app:$APP_PW@lastmile-test-db-globale:5432/lastmile?sslmode=disable"
kubectl -n lastmile-test create secret generic spedizioni-secret --from-literal=DATABASE_URL="postgres://lastmile_app:$APP_PW@lastmile-test-db-spedizioni:5432/lastmile?sslmode=disable"

& "C:\Program Files\Git\usr\bin\openssl.exe" req -x509 -newkey rsa:2048 -nodes -days 365 `
  -keyout tls.key -out tls.crt -subj "/CN=lastmile.test" `
  -addext "subjectAltName=DNS:lastmile.test"
kubectl -n lastmile-test create secret tls lastmile-tls --cert=tls.crt --key=tls.key
Remove-Item tls.key, tls.crt

kubectl -n lastmile-test get secret backend-comune-secret utenti-secret spedizioni-secret lastmile-tls
Remove-Variable ADMIN_PW, APP_PW
```

Il certificato va nel Secret `lastmile-tls`, lo stesso che in TEST su server crea cert-manager. Chiave e certificato si cancellano subito dal disco: restano solo nel cluster.

### 6\. Le immagini

Il cluster di Docker Desktop gira in un container a parte (`desktop-control-plane`) e non vede le immagini di Docker: si costruiscono e si caricano nel nodo, con lo stesso nome dei manifest.

```
docker build --build-arg SERVIZIO=utenti     -t localhost:32000/lastmile/utenti:2.5.0     backend
docker build --build-arg SERVIZIO=spedizioni -t localhost:32000/lastmile/spedizioni:2.5.1 backend
docker build -t localhost:32000/lastmile/frontend:1.6.0 flutter_app

docker save -o lastmile.tar localhost:32000/lastmile/utenti:2.5.0 `
  localhost:32000/lastmile/spedizioni:2.5.1 localhost:32000/lastmile/frontend:1.6.0
docker cp lastmile.tar desktop-control-plane:/lastmile.tar
docker exec desktop-control-plane ctr -n k8s.io images import /lastmile.tar
docker exec desktop-control-plane rm /lastmile.tar; Remove-Item lastmile.tar
docker exec desktop-control-plane crictl images | Select-String lastmile
```

- Il build del frontend richiede qualche minuto.  
- L'archivio va scritto su un file e non passato con una pipe: PowerShell 5.1 lo rovinerebbe.  
- Con un tag fisso il cluster non prova a scaricare le immagini e usa quelle caricate.

### 7\. Avvio

```
kubectl apply -k config/test
kubectl -n lastmile-test get pods -w
```

Aspetta 7 Pod Running e READY 1/1 (Ctrl+C per uscire). L'annotazione di cert-manager nell'Ingress viene ignorata, perché cert-manager non è installato: resta il certificato del passo 5\.

### 8\. Verifica

- apri `https://lastmile.test`, accetta l'avviso del certificato, entra con `operatore@veloce24.test` / `PasswordProva1`;  
    
- da terminale (`curl.exe`, non l'alias di PowerShell; `-k` accetta il certificato auto-firmato):

```
curl.exe -sk -o NUL -w "%{http_code}\n" https://lastmile.test/api/motivi
```

  deve rispondere `401`.

### Spegnere e togliere tutto

```
kubectl delete -k config/test        # cancella anche il namespace lastmile-test, con i suoi Secret
docker rm -f lastmile-test-db-globale lastmile-test-db-spedizioni
```

Per spegnere senza cancellare: `kubectl -n lastmile-test scale deploy utenti spedizioni frontend --replicas=0` e `docker stop lastmile-test-db-globale lastmile-test-db-spedizioni`. Alla fine si può togliere la riga dal file hosts.

---

## PROD

PROD usa gli stessi manifest di TEST con l'overlay `config/prod/`, che cambia solo quello che deve essere diverso:

- namespace `lastmile-prod`;  
- immagini dal registry di produzione;  
- dominio del cliente, con il certificato nel Secret `lastmile-prod-tls`.

Comandi in bash, dalla radice del repository, su una macchina con `kubectl` collegato al cluster di produzione e Docker.

### Cosa serve prima

| Cosa | Perché |
| :---- | :---- |
| **Un cluster Kubernetes di produzione** (servizio gestito o server come quello di TEST) con un indirizzo pubblico per l'Ingress, porte 80 e 443 | ci girano servizi e frontend |
| **Il dominio del cliente**, con accesso al DNS | indirizzo e certificato |
| **Un registry di immagini** raggiungibile dai nodi del cluster | PROD non usa `localhost:32000`. Se il registry è privato, i nodi devono avere le credenziali per scaricare |
| **Due PostgreSQL 16 gestiti**, separati da quelli di TEST, con backup automatici di almeno 14 giorni e ripristino a un momento preciso | sono gli unici backup: il cluster non ne fa |
| **Le stesse versioni delle immagini già provate in TEST** | in PROD arriva solo quello che ha già funzionato |
| kubectl, Docker, git e un'email del team |  |

### 

### 1\. Valori di PROD nel repository

Sostituisci i segnaposto con il dominio del cliente e con il registry:

```sh
sed -i 's/lastmile\.veloce24\.example/app.dominiocliente.it/g' config/prod/ingress-patch.yaml config/prod/configmap-prod.yaml
sed -i 's#registry\.veloce24\.example#<registry>#g' config/prod/kustomization.yaml
grep -n "dominiocliente\|<registry>" config/prod/*.yaml
```

- **Dominio:** compare nell'host e nel certificato (`ingress-patch.yaml`), poi in `CORS_ORIGIN` e `LINK_RECUPERO_PASSWORD` (`configmap-prod.yaml`).  
- **Registry:** sta nella sezione `images` di `kustomization.yaml`.

Controlla che `kubectl kustomize config/prod` mostri il dominio e le immagini giuste.

### 2\. Ingress controller, cert-manager ed emittente

Se PROD sta sullo stesso cluster di TEST ci sono già: salta questo passo. Altrimenti:

```sh
kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.12.1/deploy/static/provider/cloud/deploy.yaml
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.16.2/cert-manager.yaml
kubectl -n cert-manager rollout status deploy/cert-manager-webhook
kubectl apply -f k8s/letsencrypt.yaml          # con l'email del team (vedi TEST, passo 3)
kubectl get ingressclass                       # deve esserci nginx
```

### 3\. DNS

```sh
kubectl -n ingress-nginx get svc ingress-nginx-controller      # EXTERNAL-IP
```

Crea un record A (o CNAME) dal dominio del cliente a quell'indirizzo, e verifica con `nslookup app.dominiocliente.it`.

### 4\. I database

Come in TEST (passo 6), con tre differenze:

- database **separati** da quelli di TEST;  
- accesso solo dai nodi del cluster di produzione;  
- **`DATI=nessuno`**: solo lo schema, perché gli utenti di prova hanno una password che tutti conoscono.

```sh
APP_PW=$(openssl rand -hex 24)

docker run --rm -it -v "$PWD/db:/db:ro" \
  -e PGHOST=<host-db-globale> -e PGUSER=<amministratore> -e PGDATABASE=lastmile -e PGSSLMODE=require \
  -e PARTE=globale -e DATI=nessuno \
  -e APP_DB_USER=lastmile_app -e APP_DB_PASSWORD="$APP_PW" \
  postgres:16-alpine sh /db/inizializza.sh

docker run --rm -it -v "$PWD/db:/db:ro" \
  -e PGHOST=<host-db-spedizioni> -e PGUSER=<amministratore> -e PGDATABASE=lastmile -e PGSSLMODE=require \
  -e PARTE=spedizioni -e DATI=nessuno \
  -e APP_DB_USER=lastmile_app -e APP_DB_PASSWORD="$APP_PW" \
  postgres:16-alpine sh /db/inizializza.sh
```

Controlla nella console del servizio che i backup automatici siano attivi su tutti e due, con almeno 14 giorni.

### 5\. Namespace e Secret

Nella stessa sessione, con valori **nuovi**, mai quelli di TEST:

```sh
kubectl create namespace lastmile-prod
JWT=$(openssl rand -hex 32); INT=$(openssl rand -hex 32)

kubectl -n lastmile-prod create secret generic backend-comune-secret \
  --from-literal=JWT_SEGRETO="$JWT" --from-literal=CHIAVE_INTERNA="$INT"
kubectl -n lastmile-prod create secret generic utenti-secret \
  --from-literal=DATABASE_URL="postgres://lastmile_app:$APP_PW@<host-db-globale>:5432/lastmile?sslmode=require"
kubectl -n lastmile-prod create secret generic spedizioni-secret \
  --from-literal=DATABASE_URL="postgres://lastmile_app:$APP_PW@<host-db-spedizioni>:5432/lastmile?sslmode=require"

kubectl -n lastmile-prod get secret backend-comune-secret utenti-secret spedizioni-secret
unset APP_PW JWT INT
```

### 6\. Le immagini

Le stesse versioni provate in TEST, pubblicate nel registry di produzione:

```sh
docker login <registry>
for i in utenti:2.5.0 spedizioni:2.5.0 frontend:1.6.0; do
  docker tag localhost:32000/lastmile/$i <registry>/lastmile/$i
  docker push <registry>/lastmile/$i
done
```

Se le immagini non sono su questa macchina, si costruiscono dagli stessi sorgenti (TEST, passo 8\) con il nome del registry.

### 7\. Primo rilascio

```sh
kubectl apply -k config/prod
kubectl -n lastmile-prod get pods -w           # 7 Pod Running: 2 utenti, 3 spedizioni, 2 frontend
kubectl -n lastmile-prod get certificate       # lastmile-prod-tls READY True
```

### 8\. Primo amministratore

Il database è vuoto, quindi non c'è nessun utente per entrare. Il primo amministratore si crea sul database globale con `db/globale/primo_amministratore.sql`, che chiede nome, cognome, email, telefono e password a terminale (la password non finisce in un file):

```sh
docker run --rm -it -v "$PWD/db:/db:ro" \
  -e PGHOST=<host-db-globale> -e PGUSER=<amministratore> -e PGDATABASE=lastmile -e PGSSLMODE=require \
  postgres:16-alpine psql -f /db/globale/primo_amministratore.sql
```

Da lì l'amministratore entra dall'app e crea sedi, operatori e corrieri. I motivi dei tentativi falliti sono già nello schema.

### 9\. Verifica

- `https://app.dominiocliente.it` apre il login senza avvisi del browser e l'amministratore entra;  
- gli utenti di prova non esistono (il login di `operatore@veloce24.test` dà 401);  
- `curl -s -o /dev/null -w "%{http_code}\n" https://app.dominiocliente.it/api/motivi` → `401`;  
- `kubectl -n lastmile-prod get pods`: tutti READY, nessun riavvio.

Rilasci successivi, rollback, checklist, backup e ripristino: `docs/deployment.md`.

---

## Se qualcosa non va (tutti gli ambienti)

| Cosa vedi | Cosa controllare |
| :---- | :---- |
| Pod in `CreateContainerConfigError` | manca un Secret: `kubectl get secret` (in PROD con `-n lastmile-prod`) |
| Pod in `ImagePullBackOff` / `ErrImageNeverPull` | immagine non nel registry, non caricata nel nodo o con un tag diverso |
| Pod fermi in `Init:0/1` | il database non risponde: `kubectl logs <pod> -c aspetta-db`, poi firewall del database e host nel `DATABASE_URL` |
| `CrashLoopBackOff` | `kubectl logs <pod>`: di solito una password sbagliata nel `DATABASE_URL` |
| Certificato non READY, avviso nel browser (TEST su server, PROD) | `kubectl describe certificate`, `kubectl describe challenge`: DNS sbagliato, porta 80 chiusa o classe dell'Ingress sbagliata |
| 404 della pagina di nginx invece del sito | il nome con cui apri il sito non è quello della regola dell'Ingress (sul PC: riga nel file hosts) |
| 401 sulle spedizioni con un token appena preso | `JWT_SEGRETO` diverso tra i due servizi |

**Mail di recupero password (facoltativo).** Senza configurazione SMTP le mail non partono: il servizio utenti le scrive nel log (`kubectl logs deploy/utenti`). Per inviarle davvero servono `SMTP_HOST`, `SMTP_PORT`, `SMTP_UTENTE`, `SMTP_PASSWORD` e `SMTP_MITTENTE`.

## Stato del progetto

- **Fatto:** RF1, RF2, RF3, RF4, RF5, RF6, RF7, RF8, RF9, RF10, RF11, RF12, RF13, RF14, RF15, RF16, RF17  
  Lez 10 

  **Da fare:**  
  - suggerimenti AI (RF18, RF19);  
  - Pipeline CI/CD

## Come contribuire

Branch strategy, convenzioni di commit e Definition of Done sono in [`CONTRIBUTING.md`](./CONTRIBUTING.md): leggetelo prima di aprire il primo branch.