# Immagine di uno dei due microservizi: SERVIZIO=utenti oppure SERVIZIO=spedizioni
# (cmd/utenti, cmd/spedizioni). Stesso codice, due programmi, due immagini. Si costruiscono
# una volta sola, con docker compose, con il tag della versione (lastmile/utenti:2.5.0);
# TEST e PROD usano le stesse immagini con lo stesso tag, copiate nel loro registry:
#   docker compose --env-file config/dev/dev.env build utenti spedizioni
#   docker tag lastmile/utenti:2.5.0 localhost:32000/lastmile/utenti:2.5.0
# poi docker push (docs/deploy-kubernetes.md, "Immagini").

# fase 1: compila
FROM golang:1.26-alpine AS build
ARG SERVIZIO=utenti
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /servizio ./cmd/${SERVIZIO}

# fase 2: esegue (immagine minima, utente non root)
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /servizio /servizio
USER nonroot
EXPOSE 8080
CMD ["/servizio"]
