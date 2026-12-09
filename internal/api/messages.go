package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/alaa-ilehi/wasalni/internal/application"
	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// messageJSON : entrée de POST /rides/{id}/messages.
type messageJSON struct {
	Destinataire string `json:"recipient"`
	Contenu      string `json:"content"`
}

// messageReponseJSON : sortie de POST /rides/{id}/messages.
type messageReponseJSON struct {
	Identifiant  string `json:"id"`
	Trajet       string `json:"ride_id"`
	Expediteur   string `json:"sender"`
	Destinataire string `json:"recipient"`
	Contenu      string `json:"content"`
	CreeLe       string `json:"created_at"`
}

func messageVersJSON(m domain.Message) messageReponseJSON {
	return messageReponseJSON{
		Identifiant:  m.Identifiant,
		Trajet:       m.Trajet,
		Expediteur:   m.Expediteur,
		Destinataire: m.Destinataire,
		Contenu:      m.Contenu,
		CreeLe:       m.CreeLe.UTC().Format(time.RFC3339),
	}
}

// envoyerMessage : POST /rides/{id}/messages (UC14), l'identité de l'expéditeur vient de la session.
func envoyerMessage(envoyer application.EnvoyerMessage, auth application.Authentification) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		expediteur, err := identite(r, auth)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, TailleMaxCorps)
		var entree messageJSON
		decodeur := json.NewDecoder(r.Body)
		decodeur.DisallowUnknownFields()
		if err := decodeur.Decode(&entree); err != nil {
			repondreJSON(w, http.StatusBadRequest, erreurJSON{Erreur: "corps JSON invalide"})
			return
		}

		message, err := envoyer.Executer(
			r.Context(),
			expediteur,
			r.PathValue("id"),
			entree.Destinataire,
			entree.Contenu,
		)
		if err != nil {
			repondreErreur(w, err)
			return
		}
		repondreJSON(w, http.StatusCreated, messageVersJSON(message))
	}
}

// enTeteCurseurFil porte le curseur de la page suivante (plus ancienne), absent sur la dernière page.
const enTeteCurseurFil = "X-Next-Cursor"

// lireLimiteFil : absent veut dire « la limite par défaut de l'adaptateur » ; hors bornes est une saisie invalide.
func lireLimiteFil(brut string) (int, error) {
	if brut == "" {
		return 0, nil
	}
	limite, err := strconv.Atoi(brut)
	if err != nil || limite < 1 || limite > domain.LimiteFilMax {
		return 0, fmt.Errorf("%w : la limite doit être comprise entre 1 et %d",
			domain.ErrMessageInvalide, domain.LimiteFilMax)
	}
	return limite, nil
}

// lireConversation : GET /rides/{id}/messages?with=<utilisateur>&limit=&before= (UC14 CH2, pagination CH4).
func lireConversation(lire application.LireConversation, auth application.Authentification) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acteur, err := identite(r, auth)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		parametres := r.URL.Query()
		limite, err := lireLimiteFil(parametres.Get("limit"))
		if err != nil {
			repondreErreur(w, err)
			return
		}

		page, err := lire.Executer(
			r.Context(),
			acteur,
			r.PathValue("id"),
			parametres.Get("with"),
			domain.CriteresFil{Limite: limite, Avant: parametres.Get("before")},
		)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		if page.CurseurSuivant != "" {
			w.Header().Set(enTeteCurseurFil, page.CurseurSuivant)
		}
		reponse := make([]messageReponseJSON, 0, len(page.Messages))
		for _, message := range page.Messages {
			reponse = append(reponse, messageVersJSON(message))
		}
		repondreJSON(w, http.StatusOK, reponse)
	}
}
