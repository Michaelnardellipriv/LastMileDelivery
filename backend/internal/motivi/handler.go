package motivi

import (
	"net/http"
	"time"

	"lastmiledelivery/backend/internal/httpx"
	"lastmiledelivery/backend/internal/identita"
	"lastmiledelivery/backend/internal/interno"
)

type Handler struct {
	servizio *Servizio
}

func NuovoHandler(s *Servizio) *Handler {
	return &Handler{servizio: s}
}

// Registra le rotte pubbliche dei motivi (servizio utenti; l'Ingress e il gateway del DEV
// mandano qui /api/impostazioni/motivi e /api/motivi).
func (h *Handler) Registra(rotte *httpx.Rotte, identifica, idempotente httpx.Middleware) {
	rotte.Gestisci(http.MethodGet, "/api/impostazioni/motivi", http.HandlerFunc(h.motivi), identifica)
	rotte.Gestisci(http.MethodPost, "/api/impostazioni/motivi", http.HandlerFunc(h.creaMotivo), identifica, idempotente)
	rotte.Gestisci(http.MethodPatch, "/api/impostazioni/motivi/{id}", http.HandlerFunc(h.modificaMotivo), identifica, idempotente)
	rotte.Gestisci(http.MethodGet, "/api/motivi", http.HandlerFunc(h.motiviAttivi), identifica)
}

type richiestaMotivo struct {
	Descrizione *string `json:"descrizione"`
}

type richiestaStatoMotivo struct {
	Attivo *bool `json:"attivo"`
}

type motivoDTO struct {
	ID          int64     `json:"id"`
	Descrizione string    `json:"descrizione"`
	Attivo      bool      `json:"attivo"`
	CreatoIl    time.Time `json:"creato_il"`
}

type elenco[T any] struct {
	Dati []T `json:"dati"`
}

func versoMotivoDTO(m Motivo) motivoDTO {
	return motivoDTO{ID: m.ID, Descrizione: m.Descrizione, Attivo: m.Attivo, CreatoIl: m.CreatoIl.UTC()}
}

// motiviAttivi restituisce l'elenco dei motivi pubblici ammessi: i client lo
// mostrano in un menu a tendina invece di far scrivere il motivo a mano.
func (h *Handler) motiviAttivi(w http.ResponseWriter, r *http.Request) {
	motivi, err := h.servizio.MotiviAttivi(r.Context())
	if err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	httpx.ScriviJSON(w, http.StatusOK, elenco[string]{Dati: motivi})
}

func (h *Handler) motivi(w http.ResponseWriter, r *http.Request) {
	motivi, err := h.servizio.Motivi(r.Context(), identita.DalContesto(r.Context()))
	if err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	risposta := elenco[motivoDTO]{Dati: make([]motivoDTO, len(motivi))}
	for i, m := range motivi {
		risposta.Dati[i] = versoMotivoDTO(m)
	}
	httpx.ScriviJSON(w, http.StatusOK, risposta)
}

func (h *Handler) creaMotivo(w http.ResponseWriter, r *http.Request) {
	// ruolo prima del corpo: chi non può fare l'operazione riceve 403, non le regole dei dati
	if err := soloAmministratore(identita.DalContesto(r.Context())); err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	var req richiestaMotivo
	if !httpx.LeggiCorpo(w, r, &req) {
		return
	}
	m, err := h.servizio.CreaMotivo(r.Context(), identita.DalContesto(r.Context()), req.Descrizione)
	if err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	httpx.ScriviJSON(w, http.StatusCreated, versoMotivoDTO(m))
}

func (h *Handler) modificaMotivo(w http.ResponseWriter, r *http.Request) {
	// ruolo prima del corpo: chi non può fare l'operazione riceve 403, non le regole dei dati
	if err := soloAmministratore(identita.DalContesto(r.Context())); err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	id, ok := httpx.IDDalPercorso(w, r)
	if !ok {
		return
	}
	var req richiestaStatoMotivo
	if !httpx.LeggiCorpo(w, r, &req) {
		return
	}
	m, err := h.servizio.ImpostaMotivoAttivo(r.Context(), identita.DalContesto(r.Context()), id, req.Attivo)
	if err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	httpx.ScriviJSON(w, http.StatusOK, versoMotivoDTO(m))
}

// HandlerInterno: la rotta che il servizio spedizioni chiama per avere i motivi attivi
// (protetta dalla chiave interna, non passa dall'Ingress).
type HandlerInterno struct {
	archivio archivio
}

func NuovoHandlerInterno(a archivio) *HandlerInterno {
	return &HandlerInterno{archivio: a}
}

func (h *HandlerInterno) Registra(rotte *httpx.Rotte, protetto httpx.Middleware) {
	rotte.Gestisci(http.MethodGet, interno.PercorsoMotivi, http.HandlerFunc(h.attivi), protetto)
}

func (h *HandlerInterno) attivi(w http.ResponseWriter, r *http.Request) {
	motivi, err := h.archivio.MotiviAttivi(r.Context())
	if err != nil {
		httpx.RispondiErrore(w, r, err)
		return
	}
	httpx.ScriviJSON(w, http.StatusOK, interno.Motivi{Attivi: motivi})
}
