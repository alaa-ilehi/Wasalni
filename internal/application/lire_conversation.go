package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// LireConversation : UC14 CH2/CH4, lit une page du fil entre l'appelant et un correspondant sur un trajet.
type LireConversation struct {
	trajets      domain.TrajetRepository
	reservations domain.ReservationRepository
	messages     domain.MessageRepository
	identites    domain.CredentialRepository
}

func NouveauLireConversation(
	trajets domain.TrajetRepository,
	reservations domain.ReservationRepository,
	messages domain.MessageRepository,
	identites domain.CredentialRepository,
) LireConversation {
	return LireConversation{
		trajets:      trajets,
		reservations: reservations,
		messages:     messages,
		identites:    identites,
	}
}

func (uc LireConversation) Executer(
	ctx context.Context,
	acteur, trajetID, correspondant string,
	limite int,
	avant string,
) (domain.PageMessages, error) {
	if acteur == "" {
		return domain.PageMessages{}, ErrIdentiteManquante
	}
	correspondant = strings.TrimSpace(correspondant)
	if correspondant == "" || correspondant == acteur {
		return domain.PageMessages{}, fmt.Errorf("%w : le correspondant doit être renseigné et différent de l'appelant", domain.ErrMessageInvalide)
	}
	if limite < 0 || limite > domain.LimiteMessagesMax {
		return domain.PageMessages{}, fmt.Errorf("%w : la limite doit être comprise entre 1 et %d",
			domain.ErrMessageInvalide, domain.LimiteMessagesMax)
	}

	trajet, err := uc.trajets.ParIdentifiant(ctx, trajetID)
	if err != nil {
		return domain.PageMessages{}, err
	}
	if _, err := uc.identites.ParIdentifiant(ctx, correspondant); err != nil {
		if errors.Is(err, domain.ErrIdentifiantsInvalides) {
			return domain.PageMessages{}, domain.ErrProfilIntrouvable
		}
		return domain.PageMessages{}, fmt.Errorf("lecture de l'identité du correspondant : %w", err)
	}

	if err := uc.autoriser(ctx, trajet, acteur, correspondant); err != nil {
		return domain.PageMessages{}, err
	}
	return uc.messages.ParFil(ctx, trajetID, acteur, correspondant, limite, avant)
}

func (uc LireConversation) autoriser(
	ctx context.Context,
	trajet domain.Trajet,
	acteur, correspondant string,
) error {
	if acteur != trajet.Conducteur && correspondant != trajet.Conducteur {
		return domain.ErrFilNonAutorise
	}

	participant := acteur
	if acteur == trajet.Conducteur {
		participant = correspondant
	}
	ok, err := participe(ctx, uc.reservations, participant, trajet.Identifiant)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	existe, err := uc.messages.ExisteEntre(ctx, trajet.Identifiant, acteur, correspondant)
	if err != nil {
		return fmt.Errorf("lecture du fil : %w", err)
	}
	if !existe {
		return domain.ErrFilNonAutorise
	}
	return nil
}
