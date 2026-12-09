package autenticazione_test

import (
	"lastmiledelivery/backend/internal/autenticazione"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"lastmiledelivery/backend/internal/identita"
)

const segreto = "segreto-di-prova-lungo-almeno-32-caratteri"

// firmatario: token di un'ora, sessioni di 12 ore
var firmatario = autenticazione.NuovoFirmatario([]byte(segreto), time.Hour, 12*time.Hour)

func TestTokenFirmaEVerifica(t *testing.T) {
	f := firmatario
	corriere := identita.Richiedente{Ruolo: identita.Corriere, ID: 5, IDSede: 3, Sessione: "sessione-1"}

	token, scadenza, err := f.Firma(12, corriere)
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Until(scadenza); d < 59*time.Minute || d > time.Hour {
		t.Fatalf("scadenza dopo un'ora: %v", scadenza)
	}
	r, err := f.Verifica(token)
	if err != nil || r != corriere {
		t.Fatalf("il token restituisce ruolo, id, sede e sessione: %+v %v", r, err)
	}

	// stesso segreto, ma il token è già scaduto quando viene firmato
	scaduto, _, _ := autenticazione.NuovoFirmatario([]byte(segreto), -time.Second, 12*time.Hour).Firma(12, corriere)
	if _, err := f.Verifica(scaduto); err == nil {
		t.Fatal("un token scaduto va rifiutato")
	}
}

func TestTokenNonValidi(t *testing.T) {
	f := firmatario
	token, _, _ := f.Firma(12, identita.Richiedente{Ruolo: identita.Operatore, ID: 1, Sessione: "s"})
	parti := strings.Split(token, ".")
	senzaSessione, _, _ := f.Firma(12, identita.Richiedente{Ruolo: identita.Operatore, ID: 1})

	altro := autenticazione.NuovoFirmatario([]byte("un-altro-segreto-lungo-almeno-32-caratteri"), time.Hour, 12*time.Hour)
	tokenAltro, _, _ := altro.Firma(12, identita.Richiedente{Ruolo: identita.Operatore, ID: 1, Sessione: "s"})

	corpoAmministratore := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"12","ruolo":"amministratore","id":1,"iat":0,"exp":9999999999}`))
	senzaAlgoritmo := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))

	for nome, tk := range map[string]string{
		"vuoto":                     "",
		"due parti":                 parti[0] + "." + parti[1],
		"firma di un altro segreto": tokenAltro,
		"corpo cambiato":            parti[0] + "." + corpoAmministratore + "." + parti[2],
		"algoritmo none":            senzaAlgoritmo + "." + parti[1] + ".",
		"firma troncata":            token[:len(token)-2],
		"senza sessione":            senzaSessione,
	} {
		if _, err := f.Verifica(tk); err == nil {
			t.Errorf("%s: il token va rifiutato", nome)
		}
	}
}
