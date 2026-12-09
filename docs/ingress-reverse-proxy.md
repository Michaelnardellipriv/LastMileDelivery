# Configurazione reverse proxy / Ingress

*Questo file non è un documento da consegnare a parte: è la checklist e lo scheletro commentato che vi guida a scrivere/estendere il vostro `k8s/ingress.yaml` (lezione 5). Se il vostro reverse proxy non è l'Ingress di Kubernetes ma un proxy standalone, adattate gli stessi concetti — host, path, certificato — alla sintassi del vostro strumento; il corso assume comunque MicroK8s/Kubernetes come ambiente di riferimento.*

Nel progetto il file è `k8s/base/ingress.yaml` (Ingress `lastmile-ingress`), applicato in TEST con `kubectl apply -k config/test` nel namespace `lastmile-test`. Il cluster di laboratorio è Kubernetes di Docker Desktop con ingress-nginx 1.12.1 (non MicroK8s): i comandi sono gli stessi con `kubectl` al posto di `microk8s kubectl`. Stato verificato l'08/12/2026.

## Checklist di configurazione

- [ ] **hostname**: quello assegnato dal docente al vostro team (non uno a piacere — vedi `GUIDA-DOCENTE.md` per la tabella) — usato `lastmile.test` in TEST (`k8s/base/ingress.yaml`, `config/test/configmap-test.yaml`). PROD usa `lastmile.veloce24.example` (`config/prod/ingress-patch.yaml`)  
- [x] **routing per path**, non per host, se frontend e API sono la stessa applicazione (lezione 9, slide 4): un solo nome, un solo certificato — un solo host `lastmile.test`: `/` al frontend, `/api` diviso tra `spedizioni-svc` e `utenti-svc`  
- [ ] **certificato TLS** generato con lo stesso hostname come CN/SAN — non c'è: il certificato dovrebbe chiederlo cert-manager (annotazione `cert-manager.io/cluster-issuer: letsencrypt`), che nel cluster di laboratorio non è installato. Il controller presenta il suo certificato di riserva auto firmato  
- [ ] **Secret TLS** creato nel cluster e referenziato nell'Ingress con il nome esatto (un errore di nome qui è invisibile finché non provate HTTPS) — referenziato come `lastmile-tls` ma il Secret non esiste: `Error from server (NotFound): secrets "lastmile-tls" not found`  
- [x] **`/etc/hosts`** aggiornato sul PC che usate per verificare — non solo "da qualche parte" — su Windows `C:\Windows\System32\drivers\etc\hosts`, riga `127.0.0.1 lastmile.test`

## Scheletro commentato (MicroK8s / Ingress NGINX)

Lo scheletro compilato con i valori del progetto. Rispetto allo scheletro ci sono due differenze: le API sono di due microservizi, quindi `/api` è diviso in più percorsi, e i percorsi sono espressioni regolari (`use-regex`, `pathType: ImplementationSpecific`). File completo, con i commenti: `k8s/base/ingress.yaml`.

```
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: lastmile-ingress
  annotations:
    nginx.ingress.kubernetes.io/use-regex: "true"      # percorsi come regex, vince il più lungo
    nginx.ingress.kubernetes.io/ssl-redirect: "true"   # http:// → https:// (308)
    cert-manager.io/cluster-issuer: letsencrypt         # chi crea il Secret lastmile-tls
spec:
  ingressClassName: nginx
  tls:
    - hosts: [lastmile.test]
      secretName: lastmile-tls
  rules:
    - host: lastmile.test
      http:
        paths:
          # servizio spedizioni
          - path: /api/sedi/[^/]+/impostazioni
            pathType: ImplementationSpecific
            backend: { service: { name: spedizioni-svc, port: { number: 8080 } } }
          - path: /api/spedizioni
            pathType: ImplementationSpecific
            backend: { service: { name: spedizioni-svc, port: { number: 8080 } } }
          - path: /api/corrieri/posizion      # posizione (POST) e posizioni (GET)
            pathType: ImplementationSpecific
            backend: { service: { name: spedizioni-svc, port: { number: 8080 } } }
          - path: /api/impostazioni
            pathType: ImplementationSpecific
            backend: { service: { name: spedizioni-svc, port: { number: 8080 } } }
          - path: /api/indirizzi
            pathType: ImplementationSpecific
            backend: { service: { name: spedizioni-svc, port: { number: 8080 } } }
          # servizio utenti: login, utenti, clienti, corrieri, sedi, motivi
          - path: /api/impostazioni/motivi
            pathType: ImplementationSpecific
            backend: { service: { name: utenti-svc, port: { number: 8080 } } }
          - path: /api
            pathType: ImplementationSpecific
            backend: { service: { name: utenti-svc, port: { number: 8080 } } }
          # frontend
          - path: /
            pathType: ImplementationSpecific
            backend: { service: { name: frontend-svc, port: { number: 80 } } }
```

## Generare il certificato self-signed di laboratorio

```sh
openssl req -x509 -nodes -days 30 \
  -newkey rsa:2048 \
  -keyout tls.key -out tls.crt \
  -subj "/CN=lastmile.test" \
  -addext "subjectAltName=DNS:lastmile.test"

kubectl -n lastmile-test create secret tls lastmile-tls \
  --cert=tls.crt --key=tls.key
```

*Cosa aspettarsi dal browser: al primo accesso segnalerà che il certificato non è emesso da un'autorità riconosciuta — è normale in laboratorio, si accetta l'eccezione manualmente. Un errore diverso, di corrispondenza del nome, significa che il certificato è stato generato per un hostname diverso da quello usato per la richiesta: non è lo stesso problema, non confondeteli.*

## Verifica rapida

```sh
kubectl -n lastmile-test get ingress
kubectl -n lastmile-test describe ingress lastmile-ingress   # eventi, backend risolti
curl -vk https://lastmile.test/api/motivi                    # quale certificato risponde davvero
```

