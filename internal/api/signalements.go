package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/alaa-ilehi/wasalni/internal/application"
	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// signalementJSON : corps de POST /reviews/{id}/report.
type signalementJSON struct {
	Motif string `json:"reason"`
}

// signalementReponseJSON : signalement créé, rendu une fois avec 201.
type signalementReponseJSON struct {
	Identifiant string `json:"id"`
	Avis        string `json:"review_id"`
	Auteur      string `json:"reporter"`
	Motif       string `json:"reason"`
	CreeLe      string `json:"created_at"`
}

// signalerAvis : POST /reviews/{id}/report (AV5), session requise.
func signalerAvis(signaler application.SignalerAvis, auth application.Authentification) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auteur, err := identite(r, auth)
		if err != nil {
			repondreErreur(w, err)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, tailleMaxCorpsSignalement)
		var saisie signalementJSON
		decodeur := json.NewDecoder(r.Body)
		decodeur.DisallowUnknownFields()
		if err := decodeur.Decode(&saisie); err != nil {
			repondreJSON(w, http.StatusBadRequest, erreurJSON{Erreur: "corps JSON invalide"})
			return
		}
		signalement, err := signaler.Executer(r.Context(), auteur, r.PathValue("id"), saisie.Motif)
		if err != nil {
			repondreErreur(w, err)
			return
		}
		repondreJSON(w, http.StatusCreated, signalementVersJSON(signalement))
	}
}

// tailleMaxCorpsSignalement : un motif fait au plus 500 caractères ; 16 Kio laissent la marge de l'encodage.
const tailleMaxCorpsSignalement = 16 << 10

func signalementVersJSON(s domain.Signalement) signalementReponseJSON {
	return signalementReponseJSON{
		Identifiant: s.Identifiant,
		Avis:        s.Avis,
		Auteur:      s.Auteur,
		Motif:       s.Motif,
		CreeLe:      s.CreeLe.UTC().Format(time.RFC3339),
	}
}
