package api

import (
	"net/http"

	"github.com/alaa-ilehi/wasalni/internal/application"
)

type avisTrajetJSON struct {
	Avis []evaluationReponseJSON `json:"reviews"`
}

func listerAvisTrajet(lister application.ListerAvisTrajet, auth application.Authentification) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acteur, err := identite(r, auth)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		evaluations, err := lister.Executer(r.Context(), acteur, r.PathValue("id"))
		if err != nil {
			repondreErreur(w, err)
			return
		}
		avis := make([]evaluationReponseJSON, 0, len(evaluations))
		for _, evaluation := range evaluations {
			avis = append(avis, evaluationVersJSON(evaluation))
		}
		repondreJSON(w, http.StatusOK, avisTrajetJSON{Avis: avis})
	}
}
