package configurazione

import (
	"net/http"

	"lastmiledelivery/backend/internal/httpx"
	"lastmiledelivery/backend/internal/identita"
)

type Handler struct {
	servizio *Servizio
}

func NuovoHandler(s *Servizio) *Handler {
	return &Handler{servizio: s}
}

func (h *Handler) Registra(rotte *httpx.Rotte, identifica, idempotente httpx.Middleware) {
	// ogni sede ha le sue impostazioni: l'amministratore sceglie la sede e poi i parametri
	rotte.Gestisci(http.MethodGet, "/api/sedi/{id}/impostazioni", http.HandlerFunc(h.impostazioni), identifica)
	rotte.Gestisci(http.MethodPatch, "/api/sedi/{id}/impostazioni", http.HandlerFunc(h.modificaImpostazioni), identifica, idempotente)
	// i motivi (/api/impostazioni/motivi, /api/motivi) sono del servizio utenti: pacchetto motivi
}

type richiestaImpostazioni struct {
	GiorniVisibilitaCliente *int `json:"giorni_visibilita_cliente"`
	MaxTentativiRitiro      *int `json:"max_tentativi_ritiro"`
	MaxTentativiConsegna    *int `json:"max_tentativi_consegna"`
	IntervalloPosizioneSec  *int `json:"intervallo_posizione_sec"`
}

type impostazioniDTO struct {
	IDSede                  int64 `json:"id_sede"`
	GiorniVisibilitaCliente int   `json:"giorni_visibilita_cliente"`
	MaxTentativiRitiro      int   `json:"max_tentativi_ritiro"`
	MaxTentativiConsegna    int   `json:"max_tentativi_consegna"`
	IntervalloPosizioneSec  int   `json:"intervallo_posizione_sec"`
}

func versoImpostazioniDTO(i Impostazioni) impostazioniDTO {
	return impostazioniDTO{
		IDSede: i.IDSede, GiorniVisibilitaCliente: i.GiorniVisibilitaCliente, MaxTentativiRitiro: i.MaxTentativiRitiro,
		MaxTentativiConsegna: i.MaxTentativiConsegna, IntervalloPosizioneSec: i.IntervalloPosizioneSec,
	}
}

func (h *Handler) impostazioni(w http.ResponseWriter, r *http.Request) {
	idSede, ok := httpx.IDDalPercorso(w, r)
	if !ok {
		return
	}
	imp, err := h.servizio.Impostazioni(r.Context(), identita.DalContesto(r.Context()), idSede)
	if err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	httpx.ScriviJSON(w, http.StatusOK, versoImpostazioniDTO(imp))
}

func (h *Handler) modificaImpostazioni(w http.ResponseWriter, r *http.Request) {
	// ruolo prima del corpo: chi non può fare l'operazione riceve 403, non le regole dei dati
	if err := soloAmministratore(identita.DalContesto(r.Context()), "modificare le impostazioni"); err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	idSede, ok := httpx.IDDalPercorso(w, r)
	if !ok {
		return
	}
	var req richiestaImpostazioni
	if !httpx.LeggiCorpo(w, r, &req) {
		return
	}
	imp, err := h.servizio.ModificaImpostazioni(r.Context(), identita.DalContesto(r.Context()), idSede, ModificaImpostazioni(req))
	if err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	httpx.ScriviJSON(w, http.StatusOK, versoImpostazioniDTO(imp))
}

