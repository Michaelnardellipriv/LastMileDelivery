# Modello dati — Gestione spedizioni

|  |  |
| :---- | :---- |
| **Team** | GLS |
| **Cliente** | Veloce24 |
| **Data** | 03/12/2026 |
| **Versione** | v4 — più sedi, due database (globale e spedizioni) |

Il documento descrive entità, relazioni e vincoli. Lo schema SQL completo (tipi, vincoli, trigger, Row-Level Security) è in `db/globale/schema.sql` e `db/spedizioni/schema.sql`: se questo documento e lo schema non coincidono, vale lo schema.

## 1\. Entità

Le tabelle stanno in **due database**, uno per microservizio:

- **globale** (servizio utenti): utenti e ruoli, sedi, geografia, sessioni, recupero della password, motivi;  
- **spedizioni** (servizio spedizioni): le spedizioni e tutto quello che le riguarda, le impostazioni delle sedi e la posizione dei corrieri. Ce n'è uno per ogni **gruppo di sedi**: il gruppo 0 c'è sempre, le città grandi possono averne uno a parte.

Tra i due database non ci sono chiavi esterne: le spedizioni tengono solo gli id di sedi, clienti, corrieri e operatori, e il servizio spedizioni controlla che esistano e siano attivi chiedendolo al servizio utenti (`POST /interno/risolvi`) prima di scrivere. Dettagli in `docs/microservizi.md`.

**Database globale:**

| Entità | Descrizione | Attributi essenziali (tipo logico) |
| :---- | :---- | :---- |
| Utente | chiunque acceda al sistema; i dati anagrafici e di accesso stanno qui una volta sola, i ruoli sono entità separate | id (identificativo), nome (testo), cognome (testo), prefisso (testo, es. "+39"), nr\_telefono (testo), email (testo), pwd\_hash (testo), attivo (booleano: un utente disattivato non entra più e i suoi token non valgono) |
| Cliente | ruolo di un Utente: può essere mittente o destinatario di una spedizione | id, utente (riferimento a Utente), destinatario (booleano: ha ricevuto almeno una spedizione; solo allora può entrare a seguirla) |
| Corriere | ruolo di un Utente: ritira e consegna fisicamente il pacco; lavora per una sede | id, utente (riferimento a Utente), sede (riferimento a Sede) |
| Operatore logistico | ruolo di un Utente: crea, assegna e annulla le spedizioni, segna resi e smarrimenti; lavora per una sede | id, utente (riferimento a Utente), sede (riferimento a Sede) |
| Amministratore | ruolo di un Utente: gestisce sedi, utenti, impostazioni e motivi; vede tutte le sedi | id, utente (riferimento a Utente) |
| Sede | sede operativa in una città: corrieri, operatori e spedizioni appartengono a una sede, e ritiri e consegne restano nella sua città | id, nome (testo), città, indirizzo, attiva (booleano: una sede disattivata non accetta nuove spedizioni né nuovi corrieri o operatori), gruppo\_spedizioni (intero 0–9006: il gruppo il cui database tiene le spedizioni della sede), creata\_il (data/ora) |
| Nazione |  | id, nome (testo) |
| Regione |  | id, nome (testo), nazione |
| Città |  | id, nome (testo), regione |
| Indirizzo (della sede) | l'indirizzo di una sede | id, via (testo), civico (testo), cod\_postale (testo), città |
| Sessione | un login: il token porta l'id della sessione e vale solo finché la sessione è aperta | id (128 bit casuali), utente, ruolo (operatore / corriere / cliente / amministratore), id del ruolo, sede (opzionale), creata\_il, token\_rinnovato\_il (opzionale), scade\_il (data/ora), revocata\_il e motivo\_revoca (opzionali) |
| RecuperoPassword | una richiesta di nuova password: il link inviato via email porta un token casuale, qui se ne tiene solo l'hash | id, utente, token\_hash (testo), creato\_il, scade\_il, usato\_il (data/ora, opzionale) |
| Motivo | motivo pubblico di tentativi falliti, annullamenti e perdite; uguale per tutte le sedi, gestito dall'amministratore | id, descrizione (testo), attivo (booleano), creato\_il (data/ora) |
| ChiaveIdempotenza | tabella tecnica: la risposta di una richiesta con Idempotency-Key, così una richiesta ripetuta riceve la stessa risposta, anche da un'altra replica o dopo un riavvio | chiave (testo), hash\_corpo, stato\_http, intestazioni, corpo (opzionali finché la richiesta è in corso), creata\_il (data/ora) |

**Database delle spedizioni:**

| Entità | Descrizione | Attributi essenziali (tipo logico) |
| :---- | :---- | :---- |
| Spedizione | un pacco da ritirare dal mittente e consegnare al destinatario, nella città della sua sede | id, sede, città, cod\_ordine (testo), stato (enumerazione: creata / assegnata / ritirata / in consegna / consegnata / non consegnata / persa / annullata), is\_reso (booleano), creata\_il (data/ora), dataora\_richiesta\_spedizione (data/ora), ritirata\_il (data/ora, opzionale: il primo ritiro, la registra il sistema), annullata\_il (data/ora, opzionale) |
| Indirizzo (di ritiro e consegna) | via e civico di un ritiro o di una consegna; appartiene a una sede, e quindi alla sua città | id, sede, città, via (testo), civico (testo), cod\_postale (testo), creato\_il (data/ora) |
| Assegnazione | l'affidamento di una spedizione a un corriere, deciso da un operatore | id, sede, creata\_il (data/ora) |
| Tentativo | un tentativo di ritiro o di consegna non riuscito | id, sede, tipo (enumerazione: ritiro / consegna), effettuato\_il (data/ora) |
| Nota | un commento su una spedizione, scritto da un operatore o da un corriere; pubblica (la vede anche il destinatario) o interna | id, sede, nota (testo), is\_interna (booleano), motivo (testo, opzionale), creata\_il (data/ora) |
| CambiamentoSpedizione | una riga di storico: ogni operazione fatta su una spedizione, con chi e quando | id, sede, operazione (enumerazione: creazione / modifica / annullamento), valore\_vecchio (oggetto chiave → valore, opzionale), valore\_nuovo (oggetto chiave → valore), data\_ora\_cambiamento (data/ora) |
| Impostazioni | i parametri di una sede scelti dall'amministratore; una riga per sede, creata con i valori predefiniti la prima volta che servono | sede (identificativo), intervallo\_posizione\_sec (intero, predefinito 30), giorni\_visibilita\_cliente (intero, predefinito 30), max\_tentativi\_ritiro (intero, predefinito 3), max\_tentativi\_consegna (intero, predefinito 3\) |
| UltimaPosizioneCorriere | l'ultima posizione inviata da un corriere; la vedono gli operatori (RF16). Una riga per corriere, aggiornata a ogni invio | corriere (identificativo), sede, latitudine, longitudine (numeri), rilevata\_il (data/ora) |
| SessioneRevocata | tabella tecnica: le sessioni chiuse dal servizio utenti (logout, disattivazione, cambio di sede, password nuova); il servizio spedizioni rifiuta i loro token | id, scade\_il (data/ora), motivo (testo), creata\_il (data/ora) |
| ChiaveIdempotenza | tabella tecnica: la risposta di una richiesta con Idempotency-Key, così una richiesta ripetuta riceve la stessa risposta, anche da un'altra replica o dopo un riavvio | chiave (testo), hash\_corpo, stato\_http, intestazioni, corpo (opzionali finché la richiesta è in corso), creata\_il (data/ora) |
| GruppoDatabase | tabella tecnica: una sola riga con il gruppo di sedi di questo database, così il servizio controlla di essersi collegato al database giusto | codice (intero 0–9006) |

Lo storico delle spedizioni è persistente, per questo è un'entità e non solo un attributo. CambiamentoSpedizione registra la creazione, ogni modifica di qualsiasi campo (stato, dati, corriere assegnato, reso) e gli annullamenti, con autore e data. Nelle modifiche valore\_vecchio e valore\_nuovo contengono solo i campi cambiati, ad esempio `{"stato":"assegnata"}` → `{"stato":"in consegna"}`. Lo storico che vedono amministratori e operatori aggiunge i tentativi falliti come voci "tentativo" (tipo, motivo e nota del corriere), lette dalla tabella dei tentativi.

Cliente mittente e Cliente destinatario della v1 sono un'unica entità Cliente: uno stesso cliente può essere mittente di una spedizione e destinatario di un'altra, e il ruolo lo dà la relazione con la Spedizione. Il mittente non accede al sistema: un cliente entra solo se è destinatario di almeno una spedizione (Cliente.destinatario).

Gli indirizzi stanno in due posti: nel database globale solo quelli delle sedi, nel database delle spedizioni quelli di ritiro e consegna, ognuno legato alla sua sede. Il CAP sta sull'indirizzo e non sulla città, perché una città grande ne ha molti.

## 2\. Relazioni

**Nel database globale** (chiavi esterne):

- Cliente / Corriere / Operatore logistico / Amministratore → Utente (1 a 1: ogni ruolo è di un solo Utente, e un Utente ha al massimo un ruolo)  
- Corriere → Sede, Operatore logistico → Sede (molti per sede); Cliente e Amministratore non hanno una sede  
- Sede → Città (una sede per città) e Sede → Indirizzo (nella città della sede)  
- Indirizzo → Città → Regione → Nazione (molti indirizzi per città, molte città per regione, molte regioni per nazione)  
- Sessione → Utente, RecuperoPassword → Utente (molte per utente)

**Nel database delle spedizioni** (chiavi esterne):

- Spedizione → Indirizzo, di **ritiro** (esattamente 1 per spedizione, della stessa sede)  
- Spedizione → Indirizzo, di **consegna** (esattamente 1 per spedizione, della stessa sede)  
- Spedizione → Assegnazione **corrente** (opzionale: nessuna finché la spedizione è creata; un'assegnazione è corrente per al massimo una spedizione, della stessa sede)  
- Nota → Spedizione (molte note per una spedizione)  
- Tentativo → Spedizione (molti tentativi per una spedizione)  
- Tentativo → Nota (ogni tentativo ha la sua nota, con il motivo del fallimento; la nota riguarda la stessa spedizione del tentativo)  
- CambiamentoSpedizione → Spedizione (molte righe di storico per una spedizione)

**Tra i due database** (solo l'id, senza chiave esterna):

- Spedizione → Sede e → Città  
- Spedizione → Cliente, come **mittente** (molte spedizioni per un cliente)  
- Spedizione → Cliente, come **destinatario** (molte spedizioni per un cliente; il destinatario può seguirle)  
- Spedizione → Operatore logistico, **ha creato** (molte spedizioni create da un operatore)  
- Spedizione → Operatore logistico, **ha annullato** (opzionale: solo per le spedizioni annullate)  
- Assegnazione → Operatore logistico (chi ha assegnato) e → Corriere (a chi è assegnata)  
- Nota → Operatore logistico **oppure** Corriere (l'autore: esattamente uno dei due)  
- CambiamentoSpedizione → Operatore logistico **oppure** Corriere (l'autore: esattamente uno dei due)  
- Indirizzo di ritiro e consegna → Sede e → Città  
- Impostazioni → Sede (1 a 1\)  
- UltimaPosizioneCorriere → Corriere (1 a 1\) e → Sede  
- Assegnazione, Nota, Tentativo e CambiamentoSpedizione → Sede (la stessa della spedizione)  
- Sede → database delle spedizioni: Sede.gruppo\_spedizioni è il codice di GruppoDatabase del database che tiene le spedizioni della sede

## 3\. Vincoli

**Garantiti dal database globale:**

- Ogni entità ha un id univoco.  
- email di Utente è univoca e ha un formato valido; la coppia (prefisso, nr\_telefono) è univoca.  
- prefisso ha il formato "+" seguito da 1–4 cifre; nr\_telefono ha da 4 a 15 cifre; pwd\_hash è obbligatorio e non vuoto.  
- Un Utente ha al massimo un ruolo: non può essere insieme cliente, corriere, operatore o amministratore.  
- Il ruolo di un Utente non si cambia e non si toglie: un utente che non deve più lavorare si disattiva.  
- Corrieri e operatori hanno sempre una sede.  
- Il nome di una Regione è univoco all'interno della sua Nazione; il nome di una Città è univoco all'interno della sua Regione; lo stesso indirizzo (via e civico, senza distinguere le maiuscole) compare una volta sola per città.  
- C'è al massimo una Sede per città; il nome della sede è univoco (senza distinguere le maiuscole) e non vuoto; l'indirizzo della sede è nella città della sede.  
- Il gruppo di una sede è tra 0 e 9006 e non si cambia dopo la creazione.  
- Sessione: il ruolo è uno dei quattro previsti; scade\_il è dopo creata\_il; revocata\_il e motivo\_revoca sono presenti entrambi o assenti entrambi.  
- RecuperoPassword: token\_hash è univoco; scade\_il è dopo creato\_il.  
- La descrizione di un Motivo è univoca (senza distinguere le maiuscole) e non vuota.

**Garantiti dal database delle spedizioni:**

- Ogni entità ha un id univoco. Nel database del gruppo n gli id partono da n × 10^12 \+ 1: non si ripetono tra i database dei gruppi e restano numeri esatti anche in JavaScript.  
- cod\_ordine di Spedizione è univoco nel suo database (cioè tra le sedi dello stesso gruppo).  
- stato può avere solo i valori dell'elenco definito sopra; il valore di default alla creazione è "creata". is\_reso è falso di default.  
- annullata\_il e operatore che ha annullato sono presenti entrambi o assenti entrambi; annullata\_il c'è se e solo se lo stato è "annullata".  
- annullata\_il e ritirata\_il non possono essere precedenti a creata\_il; in "creata" e "assegnata" ritirata\_il è vuota.  
- L'indirizzo di ritiro e quello di consegna appartengono alla sede della spedizione, e quindi alla sua città; lo stesso indirizzo (via e civico, senza distinguere le maiuscole) compare una volta sola per sede.  
- L'assegnazione corrente è della stessa sede della spedizione ed è corrente per al massimo una spedizione.  
- Note, tentativi e righe di storico hanno la stessa sede della loro spedizione.  
- Nota e CambiamentoSpedizione hanno esattamente un autore: un operatore oppure un corriere, mai tutti e due, mai nessuno.  
- La nota collegata a un tentativo deve riferire la stessa spedizione del tentativo.  
- Lo storico lo scrive il database: una riga "creazione" quando nasce la spedizione (autore: l'operatore che l'ha creata), una riga "annullamento" quando viene annullata (autore: l'operatore che l'ha annullata), una riga "modifica" per ogni altro cambiamento (autore: l'operatore o il corriere che il servizio dichiara nella transazione; senza autore la modifica è rifiutata).  
- Ogni spedizione ha una sola riga di storico di tipo "creazione".  
- Nello storico, valore\_vecchio è assente per la creazione e presente (e diverso da valore\_nuovo) per modifica e annullamento; entrambi sono oggetti chiave → valore.  
- Lo storico è in sola scrittura: le righe non si possono modificare né cancellare.  
- UltimaPosizioneCorriere: una riga per corriere; latitudine tra −90 e 90, longitudine tra −180 e 180\.  
- GruppoDatabase ha una sola riga, con un codice tra 0 e 9006; il gruppo non si cambia se il database ha già delle spedizioni.

**Separazione delle sedi (Row-Level Security, database delle spedizioni):**

- Su spedizioni, indirizzi, assegnazioni, note, tentativi, storico, impostazioni e ultime posizioni il database mostra e accetta solo le righe della sede di chi sta lavorando: operatori e corrieri vedono la loro sede, amministratori e clienti tutte le sedi (i clienti non hanno una sede: le loro spedizioni le filtra il backend).  
- Il backend dichiara la sede a ogni richiesta; senza, non si vede nessuna riga. È una rete di sicurezza: il backend filtra già per sede in ogni query.

**Permessi dell'utente con cui si collegano i servizi** (`db/privilegi_applicazione.sql`):

- niente cancellazioni, tranne le chiavi di idempotenza e le sessioni scadute;  
- note, tentativi, storico e indirizzi si aggiungono e non si modificano;  
- il gruppo del database è in sola lettura.

## 4\. Rappresentazione dello schema

**Database globale** (`db/globale/schema.sql`):

\-- Database GLOBALE (servizio utenti): utenti e ruoli, sedi, indirizzi e geografia.  
\-- Lo usano il login e l'amministrazione. Le spedizioni sono in un altro database  
\-- (db/spedizioni/schema.sql, servizio spedizioni): tra i due non ci sono chiavi esterne,  
\-- i servizi si chiedono i dati con le rotte /interno (backend/internal/interno).  
BEGIN;

DROP TABLE IF EXISTS chiavi\_idempotenza        CASCADE;  
DROP TABLE IF EXISTS motivi                    CASCADE;  
DROP TABLE IF EXISTS sessioni                  CASCADE;  
DROP TABLE IF EXISTS recuperi\_password         CASCADE;  
DROP TABLE IF EXISTS amministratori            CASCADE;  
DROP TABLE IF EXISTS operatori\_logistici       CASCADE;  
DROP TABLE IF EXISTS corrieri                  CASCADE;  
DROP TABLE IF EXISTS clienti                   CASCADE;  
DROP TABLE IF EXISTS sedi                      CASCADE;  
DROP TABLE IF EXISTS indirizzi                 CASCADE;  
DROP TABLE IF EXISTS citta                     CASCADE;  
DROP TABLE IF EXISTS regioni                   CASCADE;  
DROP TABLE IF EXISTS nazioni                   CASCADE;  
DROP TABLE IF EXISTS utenti                    CASCADE;

DROP FUNCTION IF EXISTS fn\_un\_solo\_ruolo() CASCADE;  
DROP FUNCTION IF EXISTS fn\_ruolo\_immutabile() CASCADE;  
DROP FUNCTION IF EXISTS fn\_gruppo\_immutabile() CASCADE;

CREATE TABLE utenti (  
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    nome         VARCHAR(100) NOT NULL,  
    cognome      VARCHAR(100) NOT NULL,  
    prefisso     VARCHAR(5)   NOT NULL,          \-- es. '+39'  
    nr\_telefono  VARCHAR(20)  NOT NULL,  
    email        VARCHAR(254) NOT NULL,  
    \-- hash bcrypt della password, obbligatorio: ogni utente nasce con la sua password  
    pwd\_hash     VARCHAR(255) NOT NULL,  
    \-- l'amministratore può disattivare un utente: non entra più e i suoi token non valgono  
    attivo       BOOLEAN      NOT NULL DEFAULT TRUE,  
    CONSTRAINT uq\_utenti\_email    UNIQUE (email),  
    CONSTRAINT uq\_utenti\_telefono UNIQUE (prefisso, nr\_telefono),  
    CONSTRAINT ck\_utenti\_prefisso CHECK (prefisso \~ '^\\+\[0-9\]{1,4}\$'),  
    CONSTRAINT ck\_utenti\_telefono CHECK (nr\_telefono \~ '^\[0-9\]{4,15}\$'),  
    CONSTRAINT ck\_utenti\_email    CHECK (email \~\* '^\[^@\\s\]+@\[^@\\s\]+\\.\[^@\\s\]+\$'),  
    CONSTRAINT ck\_utenti\_pwd\_hash CHECK (pwd\_hash \<\> '')  
);

CREATE TABLE nazioni (  
    id    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    nome  VARCHAR(100) NOT NULL UNIQUE  
);

CREATE TABLE regioni (  
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    nome        VARCHAR(100) NOT NULL,  
    id\_nazione  BIGINT NOT NULL  
                REFERENCES nazioni (id) ON UPDATE CASCADE ON DELETE RESTRICT,  
    CONSTRAINT uq\_regioni\_nome\_nazione UNIQUE (nome, id\_nazione)  
);

\-- Una città è nome \+ regione. Il CAP sta sull'indirizzo: una città grande ne ha molti.  
CREATE TABLE citta (  
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    nome         VARCHAR(100) NOT NULL,  
    id\_regione   BIGINT NOT NULL  
                 REFERENCES regioni (id) ON UPDATE CASCADE ON DELETE RESTRICT,  
    CONSTRAINT uq\_citta UNIQUE (nome, id\_regione)  
);

\-- Ogni indirizzo sta in UNA città (prima il legame era molti-a-molti).  
CREATE TABLE indirizzi (  
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    via          VARCHAR(150) NOT NULL,  
    civico       VARCHAR(10)  NOT NULL,  
    cod\_postale  VARCHAR(10)  NOT NULL,  
    id\_citta     BIGINT NOT NULL  
                 REFERENCES citta (id) ON UPDATE CASCADE ON DELETE RESTRICT,  
    \-- serve alla chiave esterna composta (indirizzo, città) delle sedi  
    CONSTRAINT uq\_indirizzi\_id\_citta UNIQUE (id, id\_citta)  
);

\-- indice che evita l'inserimeto dello stesso indirizzo 2 volte sulla stessa citta  
CREATE UNIQUE INDEX uq\_indirizzi\_via\_civico  
    ON indirizzi (id\_citta, lower(via), lower(civico));

\-- Una sede operativa per città: spedizioni, operatori e corrieri appartengono a una sede  
\-- e le consegne restano dentro la sua città. Le impostazioni della sede (tentativi,  
\-- giorni di visibilità, intervallo della posizione) sono nel database delle spedizioni.  
CREATE TABLE sedi (  
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    nome          VARCHAR(100) NOT NULL,  
    id\_citta      BIGINT NOT NULL  
                  REFERENCES citta (id) ON UPDATE CASCADE ON DELETE RESTRICT,  
    id\_indirizzo  BIGINT NOT NULL,  
    \-- una sede disattivata non accetta nuove spedizioni né nuovi corrieri o operatori;  
    \-- chi ci lavora porta a termine le spedizioni già aperte  
    attiva        BOOLEAN NOT NULL DEFAULT TRUE,  
    \-- mappa sede → database delle spedizioni: il gruppo di sedi il cui database tiene le  
    \-- spedizioni di questa sede (0 \= il database principale). Non cambia dopo la  
    \-- creazione: le spedizioni della sede sono in quel database  
    gruppo\_spedizioni SMALLINT NOT NULL DEFAULT 0,  
    creata\_il     TIMESTAMPTZ NOT NULL DEFAULT now(),

    \-- identificativo del db associato alla sede valori da 0 a 9006 (limite js) per ricavare della riga  
    \-- della richiesta http su un determinato id il db  
    CONSTRAINT ck\_sedi\_gruppo\_spedizioni CHECK (gruppo\_spedizioni BETWEEN 0 AND 9006),  
    CONSTRAINT uq\_sedi\_citta    UNIQUE (id\_citta),  
    CONSTRAINT uq\_sedi\_id\_citta UNIQUE (id, id\_citta),  
    CONSTRAINT ck\_sedi\_nome     CHECK (btrim(nome) \<\> ''),  
    \-- l'indirizzo della sede è nella città della sede  
    CONSTRAINT fk\_sedi\_indirizzo\_stessa\_citta  
        FOREIGN KEY (id\_indirizzo, id\_citta)  
        REFERENCES indirizzi (id, id\_citta) ON UPDATE CASCADE ON DELETE RESTRICT  
);  
\-- rende univoco il nome delle sedi  
CREATE UNIQUE INDEX uq\_sedi\_nome ON sedi (lower(nome));

\-- funzione che evita di associare alla sede un db che non è il suo con gli update  
CREATE FUNCTION fn\_gruppo\_immutabile()  
RETURNS trigger  
LANGUAGE plpgsql  
AS \$\$  
BEGIN  
    RAISE EXCEPTION 'Il gruppo delle spedizioni della sede % non si cambia', OLD.id  
        USING ERRCODE \= 'check\_violation', CONSTRAINT \= 'ck\_sedi\_gruppo\_immutabile';  
END;  
\$\$;

CREATE TRIGGER trg\_sedi\_gruppo\_immutabile  
BEFORE UPDATE OF gruppo\_spedizioni ON sedi  
FOR EACH ROW WHEN (OLD.gruppo\_spedizioni IS DISTINCT FROM NEW.gruppo\_spedizioni)  
EXECUTE FUNCTION fn\_gruppo\_immutabile();

CREATE TABLE clienti (  
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_utente     BIGINT NOT NULL UNIQUE  
                  REFERENCES utenti (id) ON UPDATE CASCADE ON DELETE RESTRICT,  
    \-- il cliente ha ricevuto almeno una spedizione: solo allora può entrare a seguirla.  
    \-- Le spedizioni sono nell'altro database: lo segna il servizio spedizioni quando il  
    \-- cliente diventa destinatario (POST /interno/clienti/{id}/destinatario)  
    destinatario  BOOLEAN NOT NULL DEFAULT FALSE  
);

\-- Corrieri e operatori lavorano per una sede; clienti e amministratori no.  
CREATE TABLE corrieri (  
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_utente  BIGINT NOT NULL UNIQUE  
               REFERENCES utenti (id) ON UPDATE CASCADE ON DELETE RESTRICT,  
    id\_sede    BIGINT NOT NULL  
               REFERENCES sedi (id) ON UPDATE CASCADE ON DELETE RESTRICT  
);  
\-- indice per velocizzare le ricerche sulla sede dei corrieri  
CREATE INDEX ix\_corrieri\_sede ON corrieri (id\_sede);

CREATE TABLE operatori\_logistici (  
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_utente  BIGINT NOT NULL UNIQUE  
               REFERENCES utenti (id) ON UPDATE CASCADE ON DELETE RESTRICT,  
    id\_sede    BIGINT NOT NULL  
               REFERENCES sedi (id) ON UPDATE CASCADE ON DELETE RESTRICT  
);

CREATE INDEX ix\_operatori\_sede ON operatori\_logistici (id\_sede);

CREATE TABLE amministratori (  
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_utente  BIGINT NOT NULL UNIQUE  
               REFERENCES utenti (id) ON UPDATE CASCADE ON DELETE RESTRICT  
);

\-- Un utente (cioè un'email) ha un solo ruolo: non può essere insieme cliente, corriere,  
\-- operatore o amministratore. Il blocco sulla riga dell'utente mette in fila due  
\-- inserimenti contemporanei nelle tabelle di ruoli diversi.  
CREATE FUNCTION fn\_un\_solo\_ruolo()  
RETURNS trigger  
LANGUAGE plpgsql  
AS \$\$  
BEGIN  
    PERFORM 1 FROM utenti WHERE id \= NEW.id\_utente FOR UPDATE;  
    IF (SELECT count(\*) FROM (  
            SELECT id\_utente FROM clienti             WHERE id\_utente \= NEW.id\_utente  
            UNION ALL  
            SELECT id\_utente FROM corrieri            WHERE id\_utente \= NEW.id\_utente  
            UNION ALL  
            SELECT id\_utente FROM operatori\_logistici WHERE id\_utente \= NEW.id\_utente  
            UNION ALL  
            SELECT id\_utente FROM amministratori      WHERE id\_utente \= NEW.id\_utente  
        ) AS ruoli) \> 1 THEN  
        RAISE EXCEPTION 'L''utente % ha già un ruolo: ogni email può avere un solo ruolo', NEW.id\_utente  
            USING ERRCODE \= 'unique\_violation', CONSTRAINT \= 'uq\_utenti\_un\_solo\_ruolo';  
    END IF;  
    RETURN NEW;  
END;  
\$\$;

CREATE TRIGGER trg\_clienti\_un\_solo\_ruolo  
AFTER INSERT OR UPDATE OF id\_utente ON clienti  
FOR EACH ROW EXECUTE FUNCTION fn\_un\_solo\_ruolo();

CREATE TRIGGER trg\_corrieri\_un\_solo\_ruolo  
AFTER INSERT OR UPDATE OF id\_utente ON corrieri  
FOR EACH ROW EXECUTE FUNCTION fn\_un\_solo\_ruolo();

CREATE TRIGGER trg\_operatori\_un\_solo\_ruolo  
AFTER INSERT OR UPDATE OF id\_utente ON operatori\_logistici  
FOR EACH ROW EXECUTE FUNCTION fn\_un\_solo\_ruolo();

CREATE TRIGGER trg\_amministratori\_un\_solo\_ruolo  
AFTER INSERT OR UPDATE OF id\_utente ON amministratori  
FOR EACH ROW EXECUTE FUNCTION fn\_un\_solo\_ruolo();

\-- tabella con cui salvo i token casuali generati dal backend inviati come parametro nell'  
\-- url di recupero pwd via email  
CREATE TABLE recuperi\_password (  
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_utente   BIGINT NOT NULL  
                REFERENCES utenti (id) ON UPDATE CASCADE ON DELETE CASCADE,  
    token\_hash  CHAR(64)    NOT NULL,  
    creato\_il   TIMESTAMPTZ NOT NULL DEFAULT now(),  
    scade\_il    TIMESTAMPTZ NOT NULL,  
    usato\_il    TIMESTAMPTZ NULL,  
    CONSTRAINT uq\_recuperi\_password\_token UNIQUE (token\_hash),  
    CONSTRAINT ck\_recuperi\_password\_scadenza CHECK (scade\_il \> creato\_il)  
);

CREATE INDEX ix\_recuperi\_password\_utente ON recuperi\_password (id\_utente);

\-- \===== Sessioni \=====

\-- Una riga per ogni login. Il token porta l'id della sessione (claim "sid") e vale solo  
\-- finché la sessione è aperta: il servizio utenti la controlla qui a ogni richiesta, il  
\-- servizio spedizioni riceve le sessioni chiuse (tabella sessioni\_revocate del suo  
\-- database). Si chiude con il logout, la disattivazione dell'utente, un cambio di sede o  
\-- una password nuova; scade dopo DURATA\_SESSIONE dal login.  
CREATE TABLE sessioni (  
    id             CHAR(32)     PRIMARY KEY,                 \-- 128 bit casuali  
    id\_utente      BIGINT       NOT NULL  
                   REFERENCES utenti (id) ON UPDATE CASCADE ON DELETE CASCADE,  
    ruolo          VARCHAR(20)  NOT NULL,  
    id\_ruolo       BIGINT       NOT NULL,                    \-- id nella tabella del ruolo  
     
    id\_sede        BIGINT       NULL,  
    creata\_il      TIMESTAMPTZ  NOT NULL DEFAULT now(),  
    \-- ultimo rinnovo del TOKEN (POST /api/auth/rinnova) fatto con questa sessione; la  
    \-- sessione non si rinnova: scade\_il resta login \+ DURATA\_SESSIONE. NULL \= mai rinnovato  
    token\_rinnovato\_il TIMESTAMPTZ NULL,  
    scade\_il       TIMESTAMPTZ  NOT NULL,  
    revocata\_il    TIMESTAMPTZ  NULL,  
    \-- serve al servizio spedizioni per rispondere 401 o 403 visto che è separato dal servizio utenti  
    motivo\_revoca  VARCHAR(50)  NULL,  
    CONSTRAINT ck\_sessioni\_ruolo  CHECK (ruolo IN ('operatore', 'corriere', 'cliente', 'amministratore')),  
    CONSTRAINT ck\_sessioni\_scade  CHECK (scade\_il \> creata\_il),  
    CONSTRAINT ck\_sessioni\_revoca CHECK ((revocata\_il IS NULL) \= (motivo\_revoca IS NULL))  
);

CREATE INDEX ix\_sessioni\_utente\_aperte ON sessioni (id\_utente) WHERE revocata\_il IS NULL;  
CREATE INDEX ix\_sessioni\_scadenza ON sessioni (scade\_il);

\-- Il ruolo di un utente non si cambia e non si toglie (né dall'API né con un UPDATE  
\-- diretto): un utente che non deve più lavorare si disattiva. Senza questo controllo,  
\-- spostare una riga da corrieri ad amministratori darebbe a un corriere i permessi di  
\-- amministratore.  
CREATE FUNCTION fn\_ruolo\_immutabile()  
RETURNS trigger  
LANGUAGE plpgsql  
AS \$\$  
BEGIN  
    RAISE EXCEPTION 'Il ruolo di un utente non si cambia né si toglie (tabella %): si disattiva l''utente', TG\_TABLE\_NAME  
        USING ERRCODE \= 'restrict\_violation';  
END;  
\$\$;

CREATE TRIGGER trg\_clienti\_ruolo\_immutabile  
BEFORE UPDATE OF id, id\_utente OR DELETE ON clienti  
FOR EACH ROW EXECUTE FUNCTION fn\_ruolo\_immutabile();

CREATE TRIGGER trg\_corrieri\_ruolo\_immutabile  
BEFORE UPDATE OF id, id\_utente OR DELETE ON corrieri  
FOR EACH ROW EXECUTE FUNCTION fn\_ruolo\_immutabile();

CREATE TRIGGER trg\_operatori\_ruolo\_immutabile  
BEFORE UPDATE OF id, id\_utente OR DELETE ON operatori\_logistici  
FOR EACH ROW EXECUTE FUNCTION fn\_ruolo\_immutabile();

CREATE TRIGGER trg\_amministratori\_ruolo\_immutabile  
BEFORE UPDATE OF id, id\_utente OR DELETE ON amministratori  
FOR EACH ROW EXECUTE FUNCTION fn\_ruolo\_immutabile();

\-- \===== Idempotenza \=====

\-- Le risposte alle richieste con Idempotency-Key. Stanno nel database, non nella memoria  
\-- del backend: così una richiesta ripetuta trova la risposta anche se arriva a un'altra  
\-- replica o dopo un riavvio. stato\_http NULL \= richiesta ancora in corso.  
CREATE TABLE chiavi\_idempotenza (  
    chiave        TEXT        PRIMARY KEY,   \-- ruolo:id:METODO percorso:Idempotency-Key  
    hash\_corpo    BYTEA       NOT NULL,  
    \--risposta http  
    stato\_http    INTEGER     NULL,  
    intestazioni  JSONB       NULL,  
    corpo         BYTEA       NULL,  
    \-- timestamp creazione idempotency key  
    creata\_il     TIMESTAMPTZ NOT NULL DEFAULT now(),  
    CONSTRAINT ck\_chiavi\_idempotenza\_stato CHECK (stato\_http IS NULL OR stato\_http BETWEEN 200 AND 299)  
);

CREATE INDEX ix\_chiavi\_idempotenza\_creata ON chiavi\_idempotenza (creata\_il);

\-- \===== Motivi \=====

\-- Elenco dei motivi pubblici di tentativi falliti, annullamenti e perdite: è unico  
\-- per tutte le sedi (lo gestisce il servizio utenti; il servizio spedizioni legge quelli  
\-- attivi da /interno/motivi). Un motivo non si cancella né si rinomina: si disattiva, così le  
\-- note che lo usano restano leggibili. Le note salvano il testo del motivo (note.motivo).  
CREATE TABLE motivi (  
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    descrizione  VARCHAR(100) NOT NULL,  
    attivo       BOOLEAN      NOT NULL DEFAULT TRUE,  
    creato\_il    TIMESTAMPTZ  NOT NULL DEFAULT now(),  
    CONSTRAINT ck\_motivi\_descrizione CHECK (btrim(descrizione) \<\> '')  
);

CREATE UNIQUE INDEX uq\_motivi\_descrizione ON motivi (lower(descrizione));

INSERT INTO motivi (descrizione) VALUES  
    ('mittente assente'),  
    ('pacco non pronto'),  
    ('indirizzo di ritiro errato'),  
    ('destinatario assente'),  
    ('indirizzo errato'),  
    ('rifiutata dal destinatario'),  
    ('accesso impossibile'),  
    ('richiesta del mittente'),  
    ('richiesta del destinatario'),  
    ('dati della spedizione errati'),  
    ('ritiro non riuscito'),  
    ('smarrita in deposito'),  
    ('smarrita durante il trasporto'),  
    ('furto'),  
    ('altro');

COMMIT;

**Database delle spedizioni** (`db/spedizioni/schema.sql`), uno per gruppo di sedi:

\-- Database delle SPEDIZIONI (servizio spedizioni): spedizioni, assegnazioni, note,  
\-- tentativi, storico, impostazioni delle sedi e ultima posizione dei corrieri.  
\-- I motivi pubblici sono nel database globale (servizio utenti), uguali per tutte le sedi.  
\--  
\-- Sedi, clienti, corrieri e operatori sono nel database globale (servizio utenti): qui ci  
\-- sono solo i loro id, senza chiave esterna. Che esistano e che siano attivi lo controlla  
\-- il servizio spedizioni chiedendolo al servizio utenti (POST /interno/risolvi) prima di  
\-- scrivere. Gli indirizzi di ritiro e consegna invece sono qui (tabella indirizzi), e la  
\-- regola "ritiro e consegna nella città della sede" è una chiave esterna.  
BEGIN;

DROP TABLE IF EXISTS gruppo\_database           CASCADE;  
DROP TABLE IF EXISTS chiavi\_idempotenza        CASCADE;  
DROP TABLE IF EXISTS sessioni\_revocate         CASCADE;  
DROP TABLE IF EXISTS ultime\_posizioni\_corrieri CASCADE;  
DROP TABLE IF EXISTS impostazioni              CASCADE;  
DROP TABLE IF EXISTS cambiamenti\_spedizioni    CASCADE;  
DROP TABLE IF EXISTS tentativi                 CASCADE;  
DROP TABLE IF EXISTS note                      CASCADE;  
DROP TABLE IF EXISTS spedizioni                CASCADE;  
DROP TABLE IF EXISTS assegnazioni              CASCADE;  
DROP TABLE IF EXISTS indirizzi                 CASCADE;

DROP FUNCTION IF EXISTS fn\_imposta\_gruppo(INTEGER) CASCADE;

DROP FUNCTION IF EXISTS fn\_traccia\_cambiamenti\_spedizioni() CASCADE;  
DROP FUNCTION IF EXISTS fn\_blocca\_modifica\_storico()        CASCADE;  
DROP FUNCTION IF EXISTS fn\_controlla\_annullamento()         CASCADE;  
DROP FUNCTION IF EXISTS fn\_sede\_visibile(BIGINT)            CASCADE;

DROP TYPE IF EXISTS tipo\_operazione\_spedizione CASCADE;  
DROP TYPE IF EXISTS stato\_spedizione           CASCADE;  
DROP TYPE IF EXISTS tipo\_tentativo             CASCADE;

CREATE TYPE tipo\_tentativo AS ENUM ('consegna', 'ritiro');

CREATE TYPE stato\_spedizione AS ENUM (  
    'creata',  
    'assegnata',  
    'ritirata',  
    'persa',  
    'in consegna',  
    'consegnata',  
    'non consegnata',  
    'annullata'  
);

CREATE TYPE tipo\_operazione\_spedizione AS ENUM (  
    'creazione',  
    'modifica',  
    'annullamento'  
);

\-- \===== Spedizioni \=====

CREATE TABLE assegnazioni (  
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    \-- sede, operatore e corriere sono nel database globale: qui solo l'id  
    id\_sede      BIGINT NOT NULL,  
    id\_operatore BIGINT NOT NULL,  
    id\_corriere  BIGINT NOT NULL,  
    creata\_il    TIMESTAMPTZ NOT NULL DEFAULT now(),  
    \-- un assegnazione appartiene a 1 sola sede  
    CONSTRAINT uq\_assegnazioni\_id\_sede UNIQUE (id, id\_sede)  
);

CREATE INDEX ix\_assegnazioni\_corriere ON assegnazioni (id\_corriere);

\-- \===== Indirizzi di ritiro e consegna \=====

CREATE TABLE indirizzi (  
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_sede      BIGINT       NOT NULL,  
    id\_citta     BIGINT       NOT NULL,  
    via          VARCHAR(150) NOT NULL,  
    civico       VARCHAR(10)  NOT NULL,  
    cod\_postale  VARCHAR(10)  NOT NULL,  
    creato\_il    TIMESTAMPTZ  NOT NULL DEFAULT now(),  
    \-- un indirizzo appartiene ad una certa sede in una determinata citta  
    CONSTRAINT uq\_indirizzi\_id\_sede UNIQUE (id, id\_sede)  
);

\-- lo stesso indirizzo una volta sola per sede (cioè per città)  
CREATE UNIQUE INDEX uq\_indirizzi\_via\_civico ON indirizzi (id\_sede, lower(via), lower(civico));

CREATE TABLE spedizioni (  
    id                            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    \-- gli id; li controlla il servizio spedizioni prima di scrivere  
    id\_sede                       BIGINT NOT NULL,  
    id\_citta                      BIGINT NOT NULL,  
    stato                         stato\_spedizione NOT NULL DEFAULT 'creata',  
    cod\_ordine                    VARCHAR(50) NOT NULL,  
    is\_reso                       BOOLEAN     NOT NULL DEFAULT FALSE,  
    id\_operatore\_ha\_annullato     BIGINT NULL,  
    annullata\_il                  TIMESTAMPTZ NULL,  
    id\_operatore\_ha\_creato        BIGINT NOT NULL,  
    creata\_il                     TIMESTAMPTZ NOT NULL DEFAULT now(),  
    id\_cliente\_mittente           BIGINT NOT NULL,  
    id\_cliente\_destinatario       BIGINT NOT NULL,  
    \-- data e ora richieste per la spedizione: le imposta l'operatore  
    dataora\_richiesta\_spedizione  TIMESTAMPTZ NOT NULL,  
    \-- data e ora del ritiro: le registra il sistema quando il corriere porta la  
    \-- spedizione in 'ritirata' (resta quella del primo ritiro)  
    ritirata\_il                   TIMESTAMPTZ NULL,  
    id\_indirizzo\_ritiro           BIGINT NOT NULL,  
    id\_indirizzo\_spedizione       BIGINT NOT NULL,  
    id\_assegnazione\_corrente      BIGINT NULL,

    CONSTRAINT uq\_spedizioni\_cod\_ordine          UNIQUE (cod\_ordine),  
    CONSTRAINT uq\_spedizioni\_assegnazione\_corr   UNIQUE (id\_assegnazione\_corrente),  
    \-- serve alle chiavi esterne composte (spedizione, sede) di note, tentativi e storico  
    CONSTRAINT uq\_spedizioni\_id\_sede             UNIQUE (id, id\_sede),

    \-- ritiro e consegna sono indirizzi della sede della spedizione (cioè della sua città)  
    CONSTRAINT fk\_spedizioni\_ritiro\_stessa\_sede  
        FOREIGN KEY (id\_indirizzo\_ritiro, id\_sede) REFERENCES indirizzi (id, id\_sede),  
    CONSTRAINT fk\_spedizioni\_consegna\_stessa\_sede  
        FOREIGN KEY (id\_indirizzo\_spedizione, id\_sede) REFERENCES indirizzi (id, id\_sede),

    \-- l'assegnazione corrente è della stessa sede  
    CONSTRAINT fk\_spedizioni\_assegnazione\_stessa\_sede  
        FOREIGN KEY (id\_assegnazione\_corrente, id\_sede)  
        REFERENCES assegnazioni (id, id\_sede) ON UPDATE CASCADE  
        ON DELETE SET NULL (id\_assegnazione\_corrente),

    \-- annullamento: operatore e data presenti entrambi o assenti entrambi  
    CONSTRAINT ck\_spedizioni\_annullamento        CHECK (  
        (id\_operatore\_ha\_annullato IS NULL) \= (annullata\_il IS NULL)  
    ),  
    \-- la data di annullamento c'è se e solo se lo stato è 'annullata'  
    CONSTRAINT ck\_spedizioni\_annullamento\_stato  CHECK (  
        (stato \= 'annullata') \= (annullata\_il IS NOT NULL)  
    ),  
    CONSTRAINT ck\_spedizioni\_date\_annullamento   CHECK (annullata\_il IS NULL OR annullata\_il \>= creata\_il),  
    CONSTRAINT ck\_spedizioni\_date\_ritiro         CHECK (ritirata\_il IS NULL OR ritirata\_il \>= creata\_il),  
    \-- prima del ritiro la data del ritiro non c'è  
    CONSTRAINT ck\_spedizioni\_ritiro\_stato        CHECK (stato NOT IN ('creata', 'assegnata') OR ritirata\_il IS NULL)  
    \-- le regole del flusso (da quale stato a quale, chi può farlo, quando serve il corriere)  
    \-- le controlla solo il backend (spedizioni/regole.go): qui restano i vincoli tra colonne  
);

\-- elenchi per sede, filtrati per stato e ordinati dalla più recente  
CREATE INDEX ix\_spedizioni\_sede\_stato ON spedizioni (id\_sede, stato, creata\_il DESC);  
CREATE INDEX ix\_spedizioni\_sede\_creata ON spedizioni (id\_sede, creata\_il DESC, id DESC);  
CREATE INDEX ix\_spedizioni\_destinatario ON spedizioni (id\_cliente\_destinatario);

CREATE TABLE note (  
    id                             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_sede                        BIGINT NOT NULL,  
    nota                           TEXT        NOT NULL,  
    is\_interna                     BOOLEAN     NOT NULL DEFAULT FALSE,  
    motivo                         VARCHAR(100) NULL,  
    creata\_il                      TIMESTAMPTZ NOT NULL DEFAULT now(),  
    \-- autore: un operatore o un corriere (id del database globale)  
    id\_operatore\_logistico\_creata  BIGINT NULL,  
    id\_corriere\_creata             BIGINT NULL,  
    id\_spedizione                  BIGINT NOT NULL,  
    CONSTRAINT fk\_note\_spedizione  
        FOREIGN KEY (id\_spedizione, id\_sede)  
        REFERENCES spedizioni (id, id\_sede) ON UPDATE CASCADE ON DELETE CASCADE,  
    \-- esattamente uno tra operatore e corriere  
    CONSTRAINT ck\_note\_autore CHECK (  
        num\_nonnulls(id\_operatore\_logistico\_creata, id\_corriere\_creata) \= 1  
    ),  
    \-- serve alla chiave esterna composta di tentativi (nota \+ spedizione)  
    CONSTRAINT uq\_note\_id\_spedizione UNIQUE (id, id\_spedizione)  
);

CREATE INDEX ix\_note\_spedizione ON note (id\_spedizione);

CREATE TABLE tentativi (  
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_sede        BIGINT NOT NULL,  
    tipo           tipo\_tentativo NOT NULL,       \-- era "isConsegna"  
    effettuato\_il  TIMESTAMPTZ    NOT NULL DEFAULT now(),  
    id\_spedizione  BIGINT NOT NULL,  
    id\_nota        BIGINT NOT NULL,  
    CONSTRAINT fk\_tentativi\_spedizione  
        FOREIGN KEY (id\_spedizione, id\_sede)  
        REFERENCES spedizioni (id, id\_sede) ON UPDATE CASCADE ON DELETE RESTRICT,  
    \-- la nota del tentativo deve essere della stessa spedizione del tentativo  
    CONSTRAINT fk\_tentativi\_nota\_stessa\_spedizione  
        FOREIGN KEY (id\_nota, id\_spedizione)  
        REFERENCES note (id, id\_spedizione) ON UPDATE CASCADE ON DELETE RESTRICT  
);

CREATE INDEX ix\_tentativi\_spedizione ON tentativi (id\_spedizione, tipo);

CREATE TABLE cambiamenti\_spedizioni (  
    id                       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  
    id\_sede                  BIGINT NOT NULL,  
    operazione               tipo\_operazione\_spedizione NOT NULL,  
    valore\_vecchio           JSONB NULL,  
    valore\_nuovo             JSONB NOT NULL,  
    data\_ora\_cambiamento     TIMESTAMPTZ NOT NULL DEFAULT now(),  
    \-- autore: un corriere o un operatore (id del database globale)  
    id\_corriere              BIGINT NULL,  
    id\_operatore             BIGINT NULL,  
    id\_spedizione            BIGINT NOT NULL,

    CONSTRAINT fk\_cambiamenti\_spedizione  
        FOREIGN KEY (id\_spedizione, id\_sede)  
        REFERENCES spedizioni (id, id\_sede) ON UPDATE CASCADE ON DELETE RESTRICT,  
    CONSTRAINT ck\_cambiamenti\_autore CHECK (  
        num\_nonnulls(id\_corriere, id\_operatore) \= 1  
    ),  
    \-- mi assicuro che ci siano json chiave \-\> valore ad es. stato-\> consegnata  
    CONSTRAINT ck\_cambiamenti\_json\_oggetti CHECK (  
        jsonb\_typeof(valore\_nuovo) \= 'object'  
        AND (valore\_vecchio IS NULL OR jsonb\_typeof(valore\_vecchio) \= 'object')  
    ),  
    CONSTRAINT ck\_cambiamenti\_valori CHECK (  
        CASE operazione  
            WHEN 'creazione' THEN valore\_vecchio IS NULL  
            ELSE valore\_vecchio IS NOT NULL AND valore\_vecchio \<\> valore\_nuovo  
        END  
    )  
);

\-- controllo se non ci siano piu stesse spedizioni con stato creazione  
CREATE UNIQUE INDEX uq\_cambiamenti\_creazione  
    ON cambiamenti\_spedizioni (id\_spedizione)  
    WHERE operazione \= 'creazione';

CREATE INDEX ix\_cambiamenti\_spedizione ON cambiamenti\_spedizioni (id\_spedizione, data\_ora\_cambiamento);

\-- funzione trigger che si occupa di popolare lo storico del db  
CREATE FUNCTION fn\_traccia\_cambiamenti\_spedizioni()  
RETURNS trigger \--funzione che si può collegare solo ad un trigger  
LANGUAGE plpgsql \--definiscon il linguaggio che voglio usare per la funzione questo è il linguaggio procedurale di postgres  
AS \$\$ \--i dollari delimitano il corpo della funzione  
\--dichiaro delle variabili  
DECLARE  
    v\_operazione   tipo\_operazione\_spedizione;  
    v\_id\_corriere  BIGINT;  
    v\_id\_operatore BIGINT;  
    v\_vecchio      JSONB;  
    v\_nuovo        JSONB;  
    \--new e old contengono i valori vecchi e nuovi dell operazione  
BEGIN  
    IF TG\_OP \= 'INSERT' THEN  
        v\_operazione   :\= 'creazione';  
        v\_id\_operatore :\= NEW.id\_operatore\_ha\_creato;  
        v\_nuovo        :\= to\_jsonb(NEW);  
    ELSE  
        \--jsonb\_each(to\_jsonb(OLD)) trasforma la riga vecchia in una tabella con una riga per campo  
        \--creo una tabella con solo le modifiche che ha subito la spezione attributo valore nuovo  
        \-- e attributo valore vecchio visualizzati come due oggetti json e poi salvo i valori nuovo e vecchio  
        \-- in due variabili v\_vecchio e v\_nuovo  
        SELECT jsonb\_object\_agg(o.key, o.value),  
               jsonb\_object\_agg(o.key, n.value)  
          INTO v\_vecchio, v\_nuovo  
          FROM jsonb\_each(to\_jsonb(OLD)) AS o  
          JOIN jsonb\_each(to\_jsonb(NEW)) AS n ON n.key \= o.key  
         WHERE o.value IS DISTINCT FROM n.value;

        \--se non ci sono nuove modifiche ma rimodifico con gli stessi valori gli attributi esco  
        IF v\_nuovo IS NULL THEN  
            RETURN NEW;  
        END IF;

        \--salvo nello storico  
        IF OLD.annullata\_il IS NULL AND NEW.annullata\_il IS NOT NULL THEN  
            v\_operazione   :\= 'annullamento';  
            v\_id\_operatore :\= NEW.id\_operatore\_ha\_annullato;  
        ELSE  
            \--setto le variabili per contenere il corriere o l'operatore corretto  
            v\_operazione   :\= 'modifica';  
            v\_id\_corriere  :\= NULLIF(current\_setting('app.id\_corriere',  true), '')::BIGINT;  
            v\_id\_operatore :\= NULLIF(current\_setting('app.id\_operatore', true), '')::BIGINT;  
            \--num\_nonnulls(…) conta quanti argomenti non sono NULL  
            IF num\_nonnulls(v\_id\_corriere, v\_id\_operatore) \<\> 1 THEN  
                RAISE EXCEPTION 'Autore della modifica non valido per la spedizione %', NEW.id  
                    USING HINT \= 'Impostare uno solo tra app.id\_operatore e app.id\_corriere '  
                                 'con SET LOCAL prima dell''UPDATE.';  
            END IF;  
        END IF;  
    END IF;

    \-- lo storico ha la stessa sede della spedizione  
    INSERT INTO cambiamenti\_spedizioni  
        (id\_sede, operazione, valore\_vecchio, valore\_nuovo,  
         id\_corriere, id\_operatore, id\_spedizione)  
    VALUES  
        (NEW.id\_sede, v\_operazione, v\_vecchio, v\_nuovo,  
         v\_id\_corriere, v\_id\_operatore, NEW.id);

    RETURN NEW;  
END;  
\$\$;

CREATE TRIGGER trg\_spedizioni\_storico\_insert  
AFTER INSERT ON spedizioni  
FOR EACH ROW  
EXECUTE FUNCTION fn\_traccia\_cambiamenti\_spedizioni();

CREATE TRIGGER trg\_spedizioni\_storico\_update  
AFTER UPDATE ON spedizioni  
FOR EACH ROW  
WHEN (OLD.\* IS DISTINCT FROM NEW.\*)  
EXECUTE FUNCTION fn\_traccia\_cambiamenti\_spedizioni();

\-- Lo storico è in sola scrittura: le righe non si possono modificare né cancellare.  
CREATE FUNCTION fn\_blocca\_modifica\_storico()  
RETURNS trigger  
LANGUAGE plpgsql  
AS \$\$  
BEGIN  
    RAISE EXCEPTION 'Lo storico delle spedizioni non può essere modificato o cancellato';  
END;  
\$\$;

CREATE TRIGGER trg\_cambiamenti\_spedizioni\_immutabile  
BEFORE UPDATE OR DELETE ON cambiamenti\_spedizioni  
FOR EACH ROW  
EXECUTE FUNCTION fn\_blocca\_modifica\_storico();

\-- \===== Configurazione dell'amministratore \=====

\-- Impostazioni di ogni sede, modificabili dall'amministratore: una riga per sede. La sede  
\-- nasce nel database globale; la sua riga qui la crea il servizio spedizioni la prima  
\-- volta che servono le impostazioni (con i valori predefiniti).  
CREATE TABLE impostazioni (  
    id\_sede                     BIGINT PRIMARY KEY,  
    \-- ogni quanti secondi il corriere invia la posizione (RF16)  
    intervallo\_posizione\_sec    INTEGER NOT NULL DEFAULT 30,  
    \-- per quanti giorni il cliente destinatario vede una spedizione chiusa  
    giorni\_visibilita\_cliente   INTEGER NOT NULL DEFAULT 30,  
    \-- tentativi falliti oltre i quali la spedizione va annullata (ritiro)  
    \-- o diventa 'non consegnata' (consegna)  
    max\_tentativi\_ritiro        INTEGER NOT NULL DEFAULT 3,  
    max\_tentativi\_consegna      INTEGER NOT NULL DEFAULT 3  
    \-- i valori ammessi (intervallo, giorni, tentativi) li controlla il backend  
    \-- (configurazione/servizio.go)  
);

\-- \===== Posizione dei corrieri (RF16) \=====

\-- Solo l'ULTIMA posizione di ogni corriere: una riga per corriere, aggiornata a ogni  
\-- invio. La tabella non cresce con il tempo (prima si teneva tutto lo storico).  
CREATE TABLE ultime\_posizioni\_corrieri (  
    id\_corriere  BIGINT PRIMARY KEY,  
    id\_sede      BIGINT NOT NULL,  
    latitudine   DOUBLE PRECISION NOT NULL,  
    longitudine  DOUBLE PRECISION NOT NULL,  
    rilevata\_il  TIMESTAMPTZ NOT NULL DEFAULT now(),  
    CONSTRAINT ck\_posizioni\_latitudine  CHECK (latitudine  BETWEEN \-90  AND 90),  
    CONSTRAINT ck\_posizioni\_longitudine CHECK (longitudine BETWEEN \-180 AND 180)  
);

CREATE INDEX ix\_ultime\_posizioni\_sede ON ultime\_posizioni\_corrieri (id\_sede);

\-- \===== Sessioni chiuse \=====

\-- Le sessioni che il servizio utenti ha chiuso (logout, disattivazione, cambio di sede,  
\-- password nuova): il servizio spedizioni rifiuta i loro token. Il servizio utenti le  
\-- comunica prima di confermare l'operazione. Le righe oltre scade\_il si cancellano: dopo  
\-- la fine della sessione il token non varrebbe comunque.  
CREATE TABLE sessioni\_revocate (  
    id        CHAR(32)    PRIMARY KEY,  
    scade\_il  TIMESTAMPTZ NOT NULL,  
    \-- motivo serve per il status code di risposta giusto  
    motivo    VARCHAR(50) NOT NULL,  
    creata\_il TIMESTAMPTZ NOT NULL DEFAULT now()  
);

CREATE INDEX ix\_sessioni\_revocate\_scadenza ON sessioni\_revocate (scade\_il);

\-- \===== Idempotenza \=====

\-- Le risposte alle richieste con Idempotency-Key. Stanno nel database, non nella memoria  
\-- del backend: così una richiesta ripetuta trova la risposta anche se arriva a un'altra  
\-- replica o dopo un riavvio. stato\_http NULL \= richiesta ancora in corso.  
CREATE TABLE chiavi\_idempotenza (  
    chiave        TEXT        PRIMARY KEY,   \-- ruolo:id:METODO percorso:Idempotency-Key  
    hash\_corpo    BYTEA       NOT NULL,  
    stato\_http    INTEGER     NULL,  
    \-- per rimandare la stessa risposta se viene richiesta (per il backend)  
    intestazioni  JSONB       NULL,  
    corpo         BYTEA       NULL,  
    creata\_il     TIMESTAMPTZ NOT NULL DEFAULT now(),  
    CONSTRAINT ck\_chiavi\_idempotenza\_stato CHECK (stato\_http IS NULL OR stato\_http BETWEEN 200 AND 299)  
);

CREATE INDEX ix\_chiavi\_idempotenza\_creata ON chiavi\_idempotenza (creata\_il);

\-- \===== Gruppo di sedi di questo database (mappa sede → database) \=====

\-- tabella che dice al db di quale gruppo fa parte cosi il backend puo verificare che il db a cui si è connesso  
\-- fa parte del gruppo che pensa che sia  
CREATE TABLE gruppo\_database (  
    \-- unica è la colonna di chiave primaria cui c'è un check che valga sempre true per fare in modo  
    \-- che ci sia sempre una row nella table  
    unica   BOOLEAN  NOT NULL DEFAULT TRUE PRIMARY KEY,  
    \-- identifica il gruppo di db a cui appartiene  
    codice  SMALLINT NOT NULL,  
    CONSTRAINT ck\_gruppo\_database\_unica  CHECK (unica),  
    \-- (codice \+ 1\) × 10^12 resta sotto 2^53: gli id sono numeri esatti anche in JavaScript  
    CONSTRAINT ck\_gruppo\_database\_codice CHECK (codice BETWEEN 0 AND 9006)  
);

\-- di default il gruppo è lo 0  
INSERT INTO gruppo\_database (codice) VALUES (0);

\-- impostazione del gruppo corretto per il db usata dal docker file per il db per settare il gruppo specificato nella config  
CREATE FUNCTION fn\_imposta\_gruppo(p\_codice INTEGER)  
RETURNS void  
LANGUAGE plpgsql  
AS \$\$  
DECLARE  
    v\_inizio   BIGINT :\= p\_codice::BIGINT \* 1000000000000;  
    v\_sequenza regclass;  
    v\_ultimo   BIGINT;  
BEGIN  
    IF p\_codice NOT BETWEEN 0 AND 9006 THEN  
        RAISE EXCEPTION 'gruppo % non valido: tra 0 e 9006', p\_codice;  
    END IF;  
    \-- spedizioni ha FORCE ROW LEVEL SECURITY: senza questa variabile un proprietario che  
    \-- non è superutente non vedrebbe nessuna riga e il controllo qui sotto non scatterebbe  
    PERFORM set\_config('app.tutte\_le\_sedi', 'si', true);  
    IF EXISTS (SELECT 1 FROM spedizioni) AND (SELECT codice FROM gruppo\_database) \<\> p\_codice THEN  
        RAISE EXCEPTION 'il database ha già delle spedizioni: il gruppo non si cambia';  
    END IF;  
    UPDATE gruppo\_database SET codice \= p\_codice;  
    FOR v\_sequenza IN  
        SELECT s.seqrelid::regclass  
        FROM pg\_sequence s  
        JOIN pg\_class c ON c.oid \= s.seqrelid  
        JOIN pg\_namespace n ON n.oid \= c.relnamespace  
        WHERE n.nspname \= 'public'  
    LOOP  
        EXECUTE format('SELECT last\_value FROM %s', v\_sequenza) INTO v\_ultimo;  
        IF v\_ultimo \< v\_inizio THEN  
            PERFORM setval(v\_sequenza, v\_inizio, true);  \-- il prossimo id è v\_inizio \+ 1  
        END IF;  
    END LOOP;  
END;  
\$\$;  
\-- revoca l'uso della funzione a tutti gli utenti tranne l'utente proprietario del del db e i superutenti  
REVOKE ALL ON FUNCTION fn\_imposta\_gruppo(INTEGER) FROM PUBLIC;

\-- \===== Row-Level Security: ogni sede vede solo i suoi dati \=====

\-- È una rete di sicurezza: il backend filtra già per sede in ogni query. A ogni richiesta  
\-- il backend dichiara chi sta lavorando con due variabili di sessione:  
\--   app.tutte\_le\_sedi \= 'si'  amministratori e clienti (i clienti non hanno una sede)  
\--   app.id\_sede       \= \<id\>  operatori e corrieri  
\-- Senza nessuna delle due (es. richiesta senza login) non si vede nessuna riga.  
\-- NB: un superutente e chi ha BYPASSRLS ignorano queste regole: il backend deve  
\-- collegarsi con un utente normale (vedi db/ruolo\_applicazione.sh).

\--funzione che imposta la rlsc  
CREATE FUNCTION fn\_sede\_visibile(p\_id\_sede BIGINT)  
RETURNS BOOLEAN  
LANGUAGE sql  
STABLE  
AS \$\$  
    SELECT current\_setting('app.tutte\_le\_sedi', true) \= 'si'  
        OR p\_id\_sede \= NULLIF(current\_setting('app.id\_sede', true), '')::BIGINT  
\$\$;

ALTER TABLE spedizioni                ENABLE ROW LEVEL SECURITY;  
ALTER TABLE assegnazioni              ENABLE ROW LEVEL SECURITY;  
ALTER TABLE note                      ENABLE ROW LEVEL SECURITY;  
ALTER TABLE tentativi                 ENABLE ROW LEVEL SECURITY;  
ALTER TABLE cambiamenti\_spedizioni    ENABLE ROW LEVEL SECURITY;  
ALTER TABLE impostazioni              ENABLE ROW LEVEL SECURITY;  
ALTER TABLE ultime\_posizioni\_corrieri ENABLE ROW LEVEL SECURITY;  
ALTER TABLE indirizzi                 ENABLE ROW LEVEL SECURITY;

\-- FORCE: le regole valgono anche per il proprietario delle tabelle  
ALTER TABLE spedizioni                FORCE ROW LEVEL SECURITY;  
ALTER TABLE assegnazioni              FORCE ROW LEVEL SECURITY;  
ALTER TABLE note                      FORCE ROW LEVEL SECURITY;  
ALTER TABLE tentativi                 FORCE ROW LEVEL SECURITY;  
ALTER TABLE cambiamenti\_spedizioni    FORCE ROW LEVEL SECURITY;  
ALTER TABLE impostazioni              FORCE ROW LEVEL SECURITY;  
ALTER TABLE ultime\_posizioni\_corrieri FORCE ROW LEVEL SECURITY;  
ALTER TABLE indirizzi                 FORCE ROW LEVEL SECURITY;

CREATE POLICY pol\_spedizioni\_sede ON spedizioni  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));  
CREATE POLICY pol\_assegnazioni\_sede ON assegnazioni  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));  
CREATE POLICY pol\_note\_sede ON note  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));  
CREATE POLICY pol\_tentativi\_sede ON tentativi  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));  
CREATE POLICY pol\_cambiamenti\_sede ON cambiamenti\_spedizioni  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));  
CREATE POLICY pol\_impostazioni\_sede ON impostazioni  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));  
CREATE POLICY pol\_ultime\_posizioni\_sede ON ultime\_posizioni\_corrieri  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));  
CREATE POLICY pol\_indirizzi\_sede ON indirizzi  
    USING (fn\_sede\_visibile(id\_sede)) WITH CHECK (fn\_sede\_visibile(id\_sede));

COMMIT;

## 5\. Evoluzioni

| Data | Cosa è cambiato | Perché |
| :---- | :---- | :---- |
| \[14/10/2026\] | v1: prima bozza dal diagramma di flusso | punto di partenza |
| \[19/10/2026\] | v2: introdotto Utente con i ruoli Cliente / Corriere / Operatore logistico / Amministratore | anagrafica e credenziali in un posto solo, senza ripeterle per ogni ruolo |
| \[19/10/2026\] | v2: Cliente mittente e Cliente destinatario unificati in Cliente | uno stesso cliente può avere entrambi i ruoli in spedizioni diverse |
| \[19/10/2026\] | v2: Indirizzo scomposto in Indirizzo / Città / Regione / Nazione; due indirizzi per spedizione (ritiro e consegna) | evitare ridondanza; il pacco va ritirato in un posto e consegnato in un altro |
| \[19/10/2026\] | v2: aggiunte Assegnazione e Nota | tracciare chi assegna a quale corriere; commenti e motivi dei tentativi falliti |
| \[19/10/2026\] | v2: CambioStato sostituito da CambiamentoSpedizione | lo storico deve registrare ogni operazione (creazione, modifica di qualsiasi campo, annullamento) con chi e quando, non solo i cambi di stato |
| \[19/10/2026\] | v2: stati "non assegnata" → "creata" e "disdetta" → "annullata" | allineamento con lo schema fisico |
| \[03/11/2026\] | v3: nessuna archiviazione separata; corrispondenza tra stati del cliente e del sistema; note pubbliche con motivo; previste PosizioneCorriere, Configurazione e Reso | risposte del cliente del 14/10 |
| \[17/11/2026\] | Impostazioni con giorni di visibilità e tentativi massimi (ritiro e consegna separati); entità Motivo; Utente.attivo | il cliente vuole che questi parametri li imposti l'amministratore invece di variabili d'ambiente e costanti; l'amministratore crea e disattiva corrieri e operatori. Nota.motivo resta testo: un motivo disattivato non cambia le note già scritte |
| \[03/12/2026\] | v4: entità Sede (una per città, con indirizzo, attiva e gruppo); corrieri e operatori legati a una sede; spedizioni, indirizzi, assegnazioni, note, tentativi, storico, impostazioni e posizioni portano la sede | il servizio lavora su più città: ogni sede gestisce le sue spedizioni e i suoi corrieri, e ritiri e consegne restano nella città della sede |
| \[03/12/2026\] | v4: due database, uno per microservizio (globale: utenti, sedi, geografia, motivi; spedizioni: tutto il resto); tra i due solo id, senza chiavi esterne | utenti e sedi cambiano di rado, le spedizioni ogni giorno: i due servizi si gestiscono e si dimensionano separatamente |
| \[03/12/2026\] | v4: un database delle spedizioni per gruppo di sedi (Sede.gruppo\_spedizioni, GruppoDatabase); id BIGINT, nel gruppo n a partire da n × 10^12 \+ 1 | una città grande può avere un database tutto suo; gli id non si ripetono tra i database e restano esatti in JavaScript |
| \[03/12/2026\] | v4: Row-Level Security per sede e utente dei servizi con i permessi minimi | rete di sicurezza: un errore del backend non mostra a una sede i dati di un'altra; storico, note e tentativi non si modificano né si cancellano nemmeno dal backend |
| \[03/12/2026\] | v4: Impostazioni per sede (una riga per sede, nel database delle spedizioni) invece di una riga globale; Motivo nel database globale, uguale per tutte le sedi | ogni sede ha i suoi parametri; i motivi pubblici sono gli stessi ovunque |
| \[03/12/2026\] | v4: PosizioneCorriere (prevista nella v3) realizzata come UltimaPosizioneCorriere: solo l'ultima posizione, una riga per corriere | agli operatori serve dove si trova il corriere adesso; la tabella non cresce nel tempo |
| \[03/12/2026\] | v4: il CAP passa dalla Città all'Indirizzo; Indirizzo → Città al posto dell'associazione molti a molti IndirizzoInCittà; gli indirizzi di ritiro e consegna nel database delle spedizioni, legati alla sede | una città grande ha molti CAP; un indirizzo sta in una sola città; "ritiro e consegna nella città della sede" diventa una chiave esterna |
| \[03/12/2026\] | v4: Spedizione.ritirata\_il; Cliente.destinatario; Tentativo registra solo i tentativi non riusciti | data del primo ritiro registrata dal sistema; entra solo chi ha ricevuto almeno una spedizione; un tentativo riuscito è il cambio di stato stesso |
| \[03/12/2026\] | v4: Sessione, SessioneRevocata, RecuperoPassword, ChiaveIdempotenza | logout e disattivazione chiudono subito i token, anche nel servizio spedizioni; recupero della password via email; una richiesta ripetuta non crea due volte la stessa cosa, anche con più repliche |
| \[03/12/2026\] | v4: i vincoli "annullabile solo se creata o assegnata" e "da assegnata in poi serve un'assegnazione" passano dal database (trigger e CHECK) al backend | le regole del flusso (da quale stato a quale, chi può farlo, quando serve il corriere) stanno in un posto solo, `spedizioni/regole.go`; nel database restano i vincoli tra le colonne |
| \[03/12/2026\] | v4: CambiamentoSpedizione.modificato\_il → data\_ora\_cambiamento; lo storico mostrato agli operatori include i tentativi falliti | allineamento con lo schema fisico; nello storico di una spedizione si vedono anche i tentativi, con motivo e nota |

## 

## 

