package application

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// NotificateurMessage est le port de notification best-effort de UC12 : le destinataire est prévenu.
type NotificateurMessage interface {
	NotifierMessage(ctx context.Context, message domain.Message) error
}

// EnvoyerMessage : UC14, une partie du fil écrit un message sur un trajet.
type EnvoyerMessage struct {
	trajets      domain.TrajetRepository
	reservations domain.ReservationRepository
	messages     domain.MessageRepository
	notificateur NotificateurMessage
}

func NouveauEnvoyerMessage(
	trajets domain.TrajetRepository,
	reservations domain.ReservationRepository,
	messages domain.MessageRepository,
	notificateur NotificateurMessage,
) EnvoyerMessage {
	return EnvoyerMessage{trajets: trajets, reservations: reservations, messages: messages, notificateur: notificateur}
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
	enregistre, err := uc.messages.Enregistrer(ctx, message)
	if err != nil {
		return domain.Message{}, err
	}
	// La notification part après l'écriture et ne peut pas la perdre (ADR 0007) ; elle survit à
	// l'annulation de la requête du client, et reste bornée par le délai du client d'envoi.
	if uc.notificateur != nil {
		if err := uc.notificateur.NotifierMessage(context.WithoutCancel(ctx), enregistre); err != nil {
			slog.Warn("notification de message échouée",
				"message", enregistre.Identifiant, "trajet", enregistre.Trajet,
				"destinataire", enregistre.Destinataire, "erreur", err)
		}
	}
	return enregistre, nil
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
