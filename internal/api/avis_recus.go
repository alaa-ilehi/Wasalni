package api

import (
	"net/http"

	"github.com/alaa-ilehi/wasalni/internal/application"
)

// avisRecusJSON : réponse de GET /users/{id}/reviews. average est nul sans aucun avis.
type avisRecusJSON struct {
	Average    *float64                `json:"average"`
	Count      int                     `json:"count"`
	Reviews    []evaluationReponseJSON `json:"reviews"`
	NextCursor *string                 `json:"next_cursor"`
}

// listerAvisRecus : GET /users/{id}/reviews, session requise, moyenne calculée à la lecture (AV2),
// avis du plus récent au plus ancien et paginés par limit/before (AV3).
// after reste accepté comme ancien nom du curseur : il désigne le même point de reprise.
func listerAvisRecus(voir application.VoirAvisRecus, auth application.Authentification) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := identite(r, auth); err != nil {
			repondreErreur(w, err)
			return
		}
		requete := r.URL.Query()
		limite, err := lireLimite(requete.Get("limit"))
		if err != nil {
			repondreErreur(w, err)
			return
		}
		curseur := requete.Get("before")
		if curseur == "" {
			curseur = requete.Get("after")
		}
		avis, err := voir.Executer(r.Context(), r.PathValue("id"), limite, curseur)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		reponse := avisRecusJSON{
			Average: avis.Moyenne,
			Count:   avis.Nombre,
			Reviews: make([]evaluationReponseJSON, 0, len(avis.Page.Evaluations)),
		}
		for _, evaluation := range avis.Page.Evaluations {
			reponse.Reviews = append(reponse.Reviews, evaluationVersJSON(evaluation))
		}
		if avis.Page.CurseurSuivant != "" {
			curseur := avis.Page.CurseurSuivant
			reponse.NextCursor = &curseur
		}
		repondreJSON(w, http.StatusOK, reponse)
	}
}
