#!/bin/sh
# Prepara un database PostgreSQL FUORI dal cluster (TEST e PROD): schema, gruppo di sedi,
# dati di prova (solo TEST) e utente normale del backend. Fa quello che nel DEV fanno da
# sole le immagini di db/Dockerfile alla prima partenza del container.
#
# Si esegue UNA volta per database, su un database vuoto, da un computer che lo raggiunge
# (psql 16). Senza installare psql, con Docker, dalla radice del repository:
#
#   docker run --rm -it -v "$PWD/db:/db:ro" \
#     -e PGHOST=<host> -e PGPORT=5432 -e PGUSER=<amministratore> -e PGDATABASE=lastmile \
#     -e PGSSLMODE=require -e PARTE=globale -e DATI=nessuno \
#     -e APP_DB_USER=lastmile_app -e APP_DB_PASSWORD=<password-app> \
#     postgres:16-alpine sh /db/inizializza.sh
#
# (PGPASSWORD non serve: se manca, lo script la chiede una volta a terminale, così non
#  resta nella cronologia dei comandi)
#
# Variabili:
#   PGHOST, PGPORT, PGUSER, PGPASSWORD, PGDATABASE, PGSSLMODE
#                     connessione, quelle standard di psql. PGUSER è l'amministratore del
#                     database (crea le tabelle e l'utente del backend), non l'utente del
#                     backend. Il database PGDATABASE deve esistere già ed essere vuoto.
#   PARTE             globale (servizio utenti) o spedizioni (servizio spedizioni)
#   DATI              prova (TEST: utenti e spedizioni di prova, password note) o nessuno
#                     (PROD e gruppi di sedi oltre lo 0: solo lo schema). Predefinito: nessuno
#   GRUPPO_SPEDIZIONI solo con PARTE=spedizioni: gruppo di sedi del database (predefinito
#                     0). Con n gli id partono da n × 10^12 + 1 (docs/microservizi.md)
#   APP_DB_USER, APP_DB_PASSWORD
#                     utente normale con cui si collega il backend (DATABASE_URL). Se esiste
#                     già (stesso server per più database) si riusa e la password non cambia.
#
# Perché un utente a parte: l'amministratore è proprietario delle tabelle e ignorerebbe la
# Row-Level Security che separa i dati delle sedi; l'utente del backend no, e ha solo i
# permessi che servono (privilegi_applicazione.sql).
set -eu

cd "$(dirname "$0")"

PARTE="${PARTE:-}"
DATI="${DATI:-nessuno}"
GRUPPO="${GRUPPO_SPEDIZIONI:-0}"

errore() { echo "inizializza.sh: $*" >&2; exit 1; }

case "$PARTE" in
    globale | spedizioni) ;;
    *) errore "PARTE deve essere globale o spedizioni" ;;
esac
case "$DATI" in
    prova | nessuno) ;;
    *) errore "DATI deve essere prova o nessuno" ;;
esac
case "$GRUPPO" in
    '' | *[!0-9]*) errore "GRUPPO_SPEDIZIONI deve essere un numero" ;;
esac
if [ "$GRUPPO" != "0" ]; then
    [ "$PARTE" = "spedizioni" ] || errore "GRUPPO_SPEDIZIONI vale solo per PARTE=spedizioni"
    # i dati di prova sono delle sedi del gruppo 0
    [ "$DATI" = "nessuno" ] || errore "un gruppo diverso da 0 si crea senza dati di prova (DATI=nessuno)"
fi
[ -n "${APP_DB_USER:-}" ] && [ -n "${APP_DB_PASSWORD:-}" ] || errore "servono APP_DB_USER e APP_DB_PASSWORD"
[ -n "${PGDATABASE:-}" ] || errore "serve PGDATABASE (il database, già creato e vuoto)"

# -q e client_min_messages: solo errori e avvisi, non le NOTICE dei DROP ... IF EXISTS
export PGOPTIONS="${PGOPTIONS:-} -c client_min_messages=warning"
psql_() { psql -X -v ON_ERROR_STOP=1 -q "$@"; }

# la password dell'amministratore una volta sola (psql la chiederebbe a ogni passo)
if [ -z "${PGPASSWORD:-}" ] && [ -t 0 ]; then
    printf 'password di %s: ' "${PGUSER:-}"
    stty -echo; read -r PGPASSWORD; stty echo; echo
    export PGPASSWORD
fi

# un database già inizializzato non si tocca: lo schema fallirebbe sulle tabelle che ci
# sono già, e i dati di prova potrebbero finire in un database vero
tabelle=$(psql_ -tA -c "SELECT count(*) FROM pg_tables WHERE schemaname = 'public'")
[ "$tabelle" = "0" ] || errore "il database $PGDATABASE ha già $tabelle tabelle: si inizializza solo un database vuoto"

echo "schema $PARTE su $PGDATABASE"
psql_ -f "$PARTE/schema.sql" >/dev/null

if [ "$GRUPPO" != "0" ]; then
    # le variabili di psql (:'gruppo') si sostituiscono solo in quello che legge da stdin
    echo "SELECT fn_imposta_gruppo(:'gruppo'::integer);" | psql_ -v gruppo="$GRUPPO" >/dev/null
    echo "gruppo di sedi $GRUPPO: id da $GRUPPO × 10^12 + 1"
fi

if [ "$DATI" = "prova" ]; then
    echo "dati di prova"
    # le tabelle delle spedizioni hanno FORCE ROW LEVEL SECURITY: anche il proprietario
    # vede e scrive solo le sedi del suo contesto. Su un database gestito l'amministratore
    # non è superutente, quindi per caricare i dati di tutte le sedi lo dice esplicitamente.
    psql_ -c "SET app.tutte_le_sedi = 'si'" -f "$PARTE/seed.sql" >/dev/null
fi

echo "utente del backend $APP_DB_USER"
psql_ -v utente="$APP_DB_USER" -v password="$APP_DB_PASSWORD" <<'SQL'
-- utente normale: niente SUPERUSER, niente BYPASSRLS, non proprietario delle tabelle.
-- Su un server con più database (globale e spedizioni insieme) esiste già: si riusa.
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE',
              :'utente', :'password')
 WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'utente') \gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), :'utente') \gexec
SELECT format('GRANT USAGE ON SCHEMA public TO %I', :'utente') \gexec
SELECT format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO %I', :'utente') \gexec
SELECT format('GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO %I', :'utente') \gexec
\set app :utente
\o /dev/null
\i privilegi_applicazione.sql
\o
SQL

echo "fatto: DATABASE_URL=postgres://$APP_DB_USER:<password>@${PGHOST:-<host>}:${PGPORT:-5432}/$PGDATABASE?sslmode=${PGSSLMODE:-require}"
