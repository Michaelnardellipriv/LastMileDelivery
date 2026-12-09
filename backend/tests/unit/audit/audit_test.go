package audit_test

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"

	"lastmiledelivery/backend/internal/audit"
)

// Un valore passato come puntatore (l'id del corriere di un'assegnazione è un *int64) si
// scrive con il numero, non con l'indirizzo di memoria (security-review.md, C3).
func TestEventoConPuntatore(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	log.SetFlags(0)
	t.Cleanup(func() { log.SetOutput(os.Stderr); log.SetFlags(log.LstdFlags) })

	ctx := audit.ConUtente(context.Background(), "operatore:5")
	idCorriere := int64(15)
	var nessuno *int64
	audit.Evento(ctx, "spedizione_assegnata", "spedizione", 42, "corriere", &idCorriere, "precedente", nessuno)

	riga := strings.TrimSpace(out.String())
	atteso := "audit utente=operatore:5 azione=spedizione_assegnata spedizione=42 corriere=15 precedente=-"
	if riga != atteso {
		t.Fatalf("riga di audit:\n%s\nattesa:\n%s", riga, atteso)
	}
}
