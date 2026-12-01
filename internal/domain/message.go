package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// MessageLongueurMax borne le contenu d'un message de UC14.
const MessageLongueurMax = 1000

const (
	LimiteMessagesParDefaut = 50
	LimiteMessagesMax       = 200
)

// Erreurs métier du chat. Aucun code HTTP ici : la correspondance vit dans l'adaptateur HTTP.
var (
	ErrMessageInvalide = errors.New("message invalide")
	ErrFilNonAutorise  = errors.New("accès au fil non autorisé")
)

// Message : un message texte échangé entre le conducteur et un passager sur un trajet (UC14).
// Le fil est identifié par le couple (trajet, conducteur, passager) ; l'expéditeur et le destinataire
// sont toujours les deux parties de ce fil.
type Message struct {
	Identifiant  string
	Trajet       string
	Expediteur   string
	Destinataire string
	Contenu      string
	CreeLe       time.Time
}

// PageMessages : une page de conversation, triée du plus ancien au plus récent.
// CurseurSuivant permet de demander la page de messages plus anciens.
type PageMessages struct {
	Messages       []Message
	CurseurSuivant string
}

// Valider applique les règles indépendantes du fil : champs obligatoires, participants distincts,
// contenu non vide et borné. L'autorisation d'écrire dans le fil est vérifiée par le cas d'utilisation.
func (m Message) Valider() error {
	contenu := strings.TrimSpace(m.Contenu)
	switch {
	case m.Trajet == "" || m.Expediteur == "" || m.Destinataire == "":
		return fmt.Errorf("%w : le trajet, l'expéditeur et le destinataire sont obligatoires", ErrMessageInvalide)
	case m.Expediteur == m.Destinataire:
		return fmt.Errorf("%w : un utilisateur ne peut pas s'écrire à lui-même", ErrMessageInvalide)
	case contenu == "":
		return fmt.Errorf("%w : le contenu est obligatoire", ErrMessageInvalide)
	case len([]rune(contenu)) > MessageLongueurMax:
		return fmt.Errorf("%w : le contenu ne peut pas dépasser %d caractères",
			ErrMessageInvalide, MessageLongueurMax)
	}
	return nil
}
