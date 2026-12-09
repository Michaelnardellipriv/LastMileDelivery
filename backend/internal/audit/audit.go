// Package audit scrive nel log le operazioni significative per la sicurezza: accessi
// riusciti e falliti, accessi negati, sessioni chiuse, cambi di stato, di sede e di
// password. Una riga per evento, con chi, cosa e su cosa:
//
//	audit utente=operatore:3 azione=spedizione_stato spedizione=42 da=assegnata a=ritirata
//
// Mai password, token, segreti o dati personali che non servono a ricostruire l'azione:
// chi chiama passa solo id e nomi di campi, non valori.
package audit

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strings"
)

type chiave struct{}

// ConUtente mette nel contesto chi sta facendo la richiesta ("ruolo:id"): lo fa il
// middleware di identità, così ogni evento della richiesta lo riporta.
func ConUtente(ctx context.Context, utente string) context.Context {
	return context.WithValue(ctx, chiave{}, utente)
}

func utente(ctx context.Context) string {
	if u, ok := ctx.Value(chiave{}).(string); ok && u != "" {
		return u
	}
	return "-"
}

//funzione che logga un evento nel seguente formato audit utente=operatore:3 azione=spedizione_stato spedizione=42 da=assegnata a=ritirata
//check: controllare che nei log non vengano scritte troppe cose inutili ogni secondo e info sensibili se in produzione 
func Evento(ctx context.Context, azione string, campi ...any) {
	var b strings.Builder
	b.WriteString("audit utente=")
	b.WriteString(utente(ctx))
	b.WriteString(" azione=")
	b.WriteString(azione)
	for i := 0; i+1 < len(campi); i += 2 {
		fmt.Fprintf(&b, " %v=%s", campi[i], pulisci(valore(campi[i+1])))
	}
	log.Print(b.String())
}

// valore: un puntatore (es. *int64 di un campo JSON facoltativo) si scrive con il valore a
// cui punta, non con l'indirizzo di memoria; nil diventa "-".
func valore(v any) string {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return "-"
		}
		return fmt.Sprint(rv.Elem().Interface())
	}
	return fmt.Sprint(v)
}

// pulisci: niente a capo né spazi nei valori, così una riga resta una riga (un valore
// scelto da chi chiama non può fingere un altro evento).
func pulisci(v string) string {
	v = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return '_'
		}
		return r
	}, v)
	if len(v) > 80 {
		v = v[:80]
	}
	return v
}
