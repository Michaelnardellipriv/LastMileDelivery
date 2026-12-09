# Procedura di rilascio e rollback

|  |  |
| :---- | :---- |
| **Progetto** | LastMileDelivery |
| **Team** | GLS — Veloce24 S.r.l. |
| **Data** | 08/12/2026 |
| **Versione documento** | 0.2 |

## 1\. Ambiente di pubblicazione

*Descrivete dove gira l'applicazione oggi: cluster, hostname assegnato, namespace. Non è teoria: sono i valori che usate davvero nei comandi sotto.*

> Cluster Kubernetes di Docker Desktop, namespace `lastmile-test` (ambiente TEST). Hostname di laboratorio: `lastmile.test`, risolto dalla riga `127.0.0.1 lastmile.test` nel file hosts di Windows (`C:\Windows\System32\drivers\etc\hosts`).  
>   
> Nel namespace girano 2 Pod `utenti`, 3 `spedizioni` e 2 `frontend`. I due database (globale e spedizioni) sono fuori dal cluster: questi sono due container Docker `lastmile-test-db-globale` e `lastmile-test-db-spedizioni`, raggiunti con i `DATABASE_URL` dei Secret `utenti-secret` e `spedizioni-secret`. Le immagini sono caricate nel nodo con il nome del registry `localhost:32000/lastmile/...` e il tag della versione (mai `latest`): oggi `utenti` 2.5.0, `spedizioni` 2.5.1, `frontend` 1.6.0 (`config/test/kustomization.yaml`).

## 2\. Come si arriva dall'esterno

*Riassumete in 3-4 righe: reverse proxy/Ingress usato, routing per host o per path, dove viene terminato il TLS. Restate agnostici sullo strumento se non è l'Ingress di Kubernetes.*

> Ingress controller **ingress-nginx 1.12.1** (Service `LoadBalancer`, su Docker Desktop porte 80 e 443 di `localhost`).  
>  Routing per **path** sullo stesso host `lastmile.test`: `/api/spedizioni`, `/api/corrieri/posizion*`, `/api/impostazioni`, `/api/indirizzi` e `/api/sedi/{id}/impostazioni` al servizio spedizioni; `/api/impostazioni/motivi` e il resto di `/api` al servizio utenti; `/` al frontend. Le rotte `/interno` non sono pubblicate. TLS terminato sull'Ingress, `http://` rimanda a `https://` (308). L'Ingress chiede il Secret `lastmile-tls` a cert-manager (annotazione `cert-manager.io/cluster-issuer: letsencrypt`), ma cert-manager in questo cluster non è installato e Let's Encrypt non emette certificati per un nome locale: il controller presenta il suo certificato auto-firmato ("Kubernetes Ingress Controller Fake Certificate"), e il browser chiede di accettare l'eccezione.

## 3\. Procedura di rilascio

*Passi numerati, riproducibili da chiunque nel team — non a memoria di una persona sola. Adattate ai comandi del vostro stack.*

Un componente alla volta, dalla radice del repository. Esempio reale: `spedizioni` 2.5.1 i passi sono gli stessi anche per gli altri componenti utenti e frontend cambiano solo i nomi delle immagini e i curl di verifica.

1. Test superati: bisogna che il componente super gli unit test in `go test ./...` in `backend/`, i test di integrazione e i `flutter test` (vedi `docs/test-plan.md`).  
2. Do all’immagine una nuova versione in `docker-compose.yml` (`image: lastmile/spedizioni:2.5.1`), poi buildo la nuova immagine `docker compose --env-file config/dev/dev.env build spedizioni`  
3. Do all’immagine un alias per poter essere pushata sul registry locale ed essere recuperata dal cluster locale `docker tag lastmile/spedizioni:2.5.1 localhost:32000/lastmile/spedizioni:2.5.1`  
4. Salvare l’immagine nel cluster per fare in modo che venga utilizzata:  
   (con MicroK8s: `docker push localhost:32000/lastmile/spedizioni:2.5.1`)  
5. Applico la nuova immagine al deploy `config/test/kustomization.yaml` (sezione `images`, `newTag: 2.5.1`), poi `kubectl apply -k config/test`  
6. Inserisco un messaggio su ciò che è cambiato `kubectl annotate deploy/spedizioni kubernetes.io/change-cause="spedizioni 2.5.1: <cosa cambia>" --overwrite`  
7. Monitoro la situazione finchè non mi compare successfully rolled out ovvero il deployment è stato completato `kubectl rollout status deployment/spedizioni`  
8. Verifica (blocco "Dopo" di `docs/checklist-rilascio.md`):  
   - `curl -k https://lastmile.test/` → 200, la pagina dell'app;  
   - `curl http://lastmile.test/` → 308 verso `https://`;  
   - `curl -k https://lastmile.test/api/motivi` → 401 JSON del backend, non 404 di nginx;  
   - login come `operatore@veloce24.test`, poi `/api/spedizioni` e `/api/sedi` → 200;  
   - `kubectl describe ingress lastmile-ingress`: ogni path con il suo Service e gli endpoint;  
   - `kubectl get pods` tutti `1/1`, `kubectl logs deploy/spedizioni --since=5m` senza errori nuovi.

## 4\. Procedura di rollback

*Il comando esatto, e il criterio con cui decidete di usarlo — non "se qualcosa non va", ma cosa osservate per deciderlo.*

> Si torna indietro se succede una di queste cose:  
> 

> - `kubectl rollout status` non arriva a `successfully rolled out` entro 60 secondi, oppure c'è un Pod nuovo in `ErrImagePull`, `ImagePullBackOff` o `CrashLoopBackOff`;  
> - una verifica del passo 8 non passa;  
> - i log mostrano errori nuovi.

>   
> Comandi:

```
kubectl rollout undo deployment/spedizioni
kubectl rollout status deployment/spedizioni
```

> Poi si ripete la verifica del passo 8 sulla versione precedente. Se il tag era stato cambiato in `config/test/kustomization.yaml`, si rimette quello buono: il rollback cambia il cluster, non il file, e il prossimo `apply` riporterebbe la versione rotta.

## 5\. Rollback eseguito in laboratorio

*Questa sezione non è ipotetica: riportate il rollback che avete davvero eseguito durante il laboratorio di oggi — comando, data/ora, output (anche riassunto), esito. Se non l'avete ancora fatto, fatelo prima di consegnare: non si scrive "si può fare", si scrive cosa è successo quando l'avete fatto.*

> 08/12/2026, 15:44 — rilascio sbagliato simulato: `spedizioni` 2.5.2, un'immagine che nel cluster non esiste.

```
$ kubectl set image deployment/spedizioni spedizioni=localhost:32000/lastmile/spedizioni:2.5.2
$ kubectl rollout status deployment/spedizioni --timeout=60s
Waiting for deployment "spedizioni" rollout to finish: 1 out of 3 new replicas have been updated...
error: timed out waiting for the condition
$ kubectl get pods -l app=spedizioni
spedizioni-75cd8bdf98-ff69n   0/1   ErrImagePull   0   63s
spedizioni-94fb8ffd5-ddb9v    1/1   Running        0   112s     (e altri due 2.5.1 Running)
```

> Durante il rilascio sbagliato l'app ha continuato a rispondere (pagina 200, `/api/spedizioni` 401 dal backend): le repliche 2.5.1 non vengono tolte finché quelle nuove non sono pronte.  
>   
> poi abbiamo fatto `kubectl rollout undo deployment/spedizioni` → `deployment.apps/spedizioni rolled back`, che ci ha dato `deployment "spedizioni" successfully rolled out`. L’ Immagine in esecuzione è tornata ad essere: `localhost:32000/lastmile/spedizioni:2.5.1`.

## 6\. Registro dei rilasci

*Una riga per ogni rilascio fatto, anche di prova.*

| Data | Versione | Esito | Rollback eseguito? |
| :---- | :---- | :---- | :---- |
| 25/11/2026 | spedizioni 2.3.0 (prova, immagine inesistente) | rollback | sì |
| 08/12/2026 | configurazione TEST: hostname `lastmile.test`, ingress-nginx 1.12.1 installato | OK | no |
| 08/12/2026 | spedizioni 2.5.1 (correzione di `bug-report-01.md`) | OK | no |
| 08/12/2026 | spedizioni 2.5.2 (prova, immagine inesistente) | rollback | sì |

