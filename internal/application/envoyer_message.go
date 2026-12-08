package application

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// EnvoyerMessage : UC14, une partie du fil écrit un message sur un trajet.
type EnvoyerMessage struct {
	trajets      domain.TrajetRepository
	reservations domain.ReservationRepository
	messages     domain.MessageRepository
}

func NouveauEnvoyerMessage(
	trajets domain.TrajetRepository,
	reservations domain.ReservationRepository,
	messages domain.MessageRepository,
) EnvoyerMessage {
	return EnvoyerMessage{trajets: trajets, reservations: reservations, messages: messages}
}

// Executer valide le contenu, vérifie que le trajet existe, puis que l'expéditeur peut écrire au
// destinataire dans ce fil. L'écriture n'est faite qu'après ces contrôles.
func (uc EnvoyerMessage) Executer(
	ctx context.Context,
	expediteur, trajetID, destinataire, contenu string,
) (domain.Message, error) {
	if expediteur == "" {
		return domain.Message{}, ErrIdentiteManquante
	}

	message := domain.Message{
		Trajet:       trajetID,
		Expediteur:   expediteur,
		Destinataire: destinataire,
		Contenu:      strings.TrimSpace(contenu),
	}
	if err := message.Valider(); err != nil {
		return domain.Message{}, err
	}

	trajet, err := uc.trajets.ParIdentifiant(ctx, trajetID)
	if err != nil {
		return domain.Message{}, err
	}
	if err := uc.autoriser(ctx, trajet, message); err != nil {
		return domain.Message{}, err
	}
	return uc.messages.Enregistrer(ctx, message)
}

// autoriser applique la règle du fil : les deux parties sont le conducteur et un passager du trajet.
// Dans les deux sens, le passager doit avoir réservé ou le fil doit déjà exister ; un tiers est refusé.
func (uc EnvoyerMessage) autoriser(ctx context.Context, trajet domain.Trajet, message domain.Message) error {
	var passager string
	switch {
	case message.Expediteur == trajet.Conducteur:
		passager = message.Destinataire
	case message.Destinataire == trajet.Conducteur:
		passager = message.Expediteur
	default:
		return domain.ErrFilNonAutorise
	}

	ok, err := participe(ctx, uc.reservations, passager, trajet.Identifiant)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	existe, err := uc.messages.ExisteEntre(ctx, trajet.Identifiant, message.Expediteur, message.Destinataire)
	if err != nil {
		return fmt.Errorf("lecture du fil : %w", err)
	}
	if existe {
		return nil
	}
	return domain.ErrFilNonAutorise
}
