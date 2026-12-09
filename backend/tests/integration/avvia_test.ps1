if (-not $env:TEST_API_URL) { $env:TEST_API_URL = "http://localhost:8080" }
# TEST_API_URL è il gateway del docker compose (o l'Ingress). I due database dei
# microservizi: TEST_DATABASE_URL è il globale (DATABASE_URL del servizio utenti),
# TEST_DATABASE_SPEDIZIONI_URL quello delle spedizioni (DATABASE_URL del servizio spedizioni)
if (-not $env:TEST_DATABASE_URL) {
    Write-Error "TEST_DATABASE_URL non impostata: usa la stessa stringa di connessione del servizio utenti (DATABASE_URL)"
    exit 1
}
if (-not $env:TEST_DATABASE_SPEDIZIONI_URL) {
    Write-Error "TEST_DATABASE_SPEDIZIONI_URL non impostata: usa la stessa stringa di connessione del servizio spedizioni (DATABASE_URL)"
    exit 1
}

go test -tags=integration -count=1 -v ./tests/integration
