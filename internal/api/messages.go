package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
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

// lireConversation : GET /rides/{id}/messages?with=<utilisateur> (UC14 CH2/CH4).
func lireConversation(lire application.LireConversation, auth application.Authentification) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acteur, err := identite(r, auth)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		limite, avant, err := lirePaginationConversation(r.URL.Query())
		if err != nil {
			repondreErreur(w, err)
			return
		}
		page, err := lire.Executer(
			r.Context(),
			acteur,
			r.PathValue("id"),
			r.URL.Query().Get("with"),
			limite,
			avant,
		)
		if err != nil {
			repondreErreur(w, err)
			return
		}

		reponse := conversationPageJSON{Messages: make([]messageReponseJSON, 0, len(page.Messages))}
		for _, message := range page.Messages {
			reponse.Messages = append(reponse.Messages, messageVersJSON(message))
		}
		if page.CurseurSuivant != "" {
			curseur := page.CurseurSuivant
			reponse.CurseurSuivant = &curseur
		}
		repondreJSON(w, http.StatusOK, reponse)
	}
}

func lirePaginationConversation(parametres url.Values) (int, string, error) {
	valeursLimite, limitePresente := parametres["limit"]
	if limitePresente && (len(valeursLimite) != 1 || valeursLimite[0] == "") {
		return 0, "", fmt.Errorf("%w : la limite doit être comprise entre 1 et %d",
			domain.ErrMessageInvalide, domain.LimiteMessagesMax)
	}
	limiteBrute := ""
	if limitePresente {
		limiteBrute = valeursLimite[0]
	}
	limite, err := lireLimiteMessages(limiteBrute)
	if err != nil {
		return 0, "", err
	}

	valeursAvant, avantPresent := parametres["before"]
	if avantPresent && (len(valeursAvant) != 1 || valeursAvant[0] == "") {
		return 0, "", domain.ErrCurseurInvalide
	}
	avant := ""
	if avantPresent {
		avant = valeursAvant[0]
	}
	return limite, avant, nil
}

func lireLimiteMessages(brut string) (int, error) {
	if brut == "" {
		return 0, nil
	}
	limite, err := strconv.Atoi(brut)
	if err != nil || limite < 1 || limite > domain.LimiteMessagesMax {
		return 0, fmt.Errorf("%w : la limite doit être comprise entre 1 et %d",
			domain.ErrMessageInvalide, domain.LimiteMessagesMax)
	}
	return limite, nil
}

type conversationPageJSON struct {
	Messages       []messageReponseJSON `json:"messages"`
	CurseurSuivant *string              `json:"next_cursor"`
}
