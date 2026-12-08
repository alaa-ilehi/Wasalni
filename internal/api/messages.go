package api

import (
	"encoding/json"
	"net/http"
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

// lireConversation : GET /rides/{id}/messages?with=<utilisateur> (UC14 CH2).
func lireConversation(lire application.LireConversation, auth application.Authentification) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acteur, err := identite(r, auth)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		messages, err := lire.Executer(
			r.Context(),
			acteur,
			r.PathValue("id"),
			r.URL.Query().Get("with"),
		)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		reponse := make([]messageReponseJSON, 0, len(messages))
		for _, message := range messages {
			reponse = append(reponse, messageVersJSON(message))
		}
		repondreJSON(w, http.StatusOK, reponse)
	}
}
