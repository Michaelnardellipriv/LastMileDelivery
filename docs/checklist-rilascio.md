# Checklist di rilascio

|  |  |
| :---- | :---- |
| **Progetto** | LastMileDelivery |
| **Team** | GLS — Veloce24 S.r.l. |
| **Data del rilascio** | 08/12/2026 |
| **Versione rilasciata** | spedizioni 2.5.1 (utenti 2.5.0 e frontend 1.6.0 invariati) |
| **Chi rilascia** | *nome di chi esegue i comandi* |

*Usatela davvero, il giorno del rilascio: spuntate le caselle mentre le fate, non tutte insieme a posteriori. Una casella non spuntata a fine rilascio è un motivo per non dirlo "fatto".*

## Prima

- [x] build e test superati (lezione 8\) — *link o riferimento all'esecuzione*: `bug-report-01.md`, "Verifica di regressione" (33 unit Go, 14 integration, 74 Flutter);  
- [x] versione taggata con un numero, **non** `latest`: `localhost:32000/lastmile/spedizioni:2.5.1`, tag in `docker-compose.yml` e in `config/test/kustomization.yaml`  
- [x] configurazione dell'ambiente di destinazione pronta e verificata (ConfigMap/Secret, lezione 6): ConfigMap `backend-config` con `https://lastmile.test`, Secret `backend-comune-secret`, `utenti-secret`, `spedizioni-secret` presenti nel namespace `lastmile-test`  
- [x] si sa già, prima di iniziare, **come si torna indietro** se qualcosa non va (comando di rollback pronto, non da inventare a caldo): `kubectl rollout undo deployment/spedizioni`

## Durante

- [x] applicato un componente alla volta, non tutti insieme: solo `spedizioni` (`kubectl apply -k config/test` → `deployment.apps/spedizioni configured`, il resto `unchanged`)  
- [x] osservato `kubectl rollout status` (o l'equivalente del vostro strumento) fino a conferma di completamento: `deployment "spedizioni" successfully rolled out`  
- [x] nessun errore nel comando di applicazione stesso

## Dopo

- [x] l'app risponde sull'hostname assegnato, in HTTPS: `https://lastmile.test/` → 200 (certificato auto-firmato del controller, cert-manager non installato)  
- [x] routing per host/path verificato: sia `/` che `/api` (o gli equivalenti del vostro progetto) rispondono dal componente giusto: `/` dal frontend, `/api/motivi` senza token 401 JSON del backend, con il login `/api/spedizioni` e `/api/corrieri/posizioni` 200 da `spedizioni-svc`, `/api/sedi` e `/api/clienti` 200 da `utenti-svc`  
- [x] nessun errore nuovo nei log rispetto a prima del rilascio: 0 righe con errori in `kubectl logs deploy/<componente> --since=5m`, stato come prima del rilascio  
- [x] esito annotato nel registro dei rilasci di `docs/deployment.md`

## Se qualcosa non va

- [x] eseguito `kubectl rollout undo deployment/<nome>` (o equivalente) — **comando reale**, con output: `kubectl rollout undo deployment/spedizioni` → `deployment.apps/spedizioni rolled back`  
- [x] rieseguita la verifica del blocco "Dopo" sulla versione precedente: 2.5.1, pagina 200, `/api/spedizioni` e `/api/sedi` 200, nessun errore nei log  
- [x] causa del problema annotata (anche solo un'ipotesi), da riprendere prima del prossimo rilascio: il tag 2.5.2 non era stato caricato nel nodo (Pod in `ErrImagePull`); prima di cambiare il tag si controlla l'immagine con `docker exec desktop-control-plane crictl images | grep spedizioni`  
- [x] esito del rollback annotato in `docs/deployment.md`, §5

## Esito finale di questo rilascio

*una riga: OK diretto, oppure rollback eseguito e poi OK — non lasciatela in bianco*

> Rilascio spedizioni 2.5.1 applicato alle 15:43, verifica OK. Rilascio di prova 2.5.2 alle 15:44, rollout fermo in `ErrImagePull`, rollback eseguito alle 15:45 e ripristinato OK sulla 2.5.1.  
