package application

import (
	"context"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// ListerAvisTrajet : lecture des évaluations d'un trajet terminé par un participant (KAN-12).
type ListerAvisTrajet struct {
	trajets      domain.TrajetRepository
	reservations domain.ReservationRepository
	evaluations  domain.EvaluationRepository
}

func NouveauListerAvisTrajet(
	trajets domain.TrajetRepository,
	reservations domain.ReservationRepository,
	evaluations domain.EvaluationRepository,
) ListerAvisTrajet {
	return ListerAvisTrajet{trajets: trajets, reservations: reservations, evaluations: evaluations}
}

func (uc ListerAvisTrajet) Executer(
	ctx context.Context,
	acteur, trajetID string,
) ([]domain.Evaluation, error) {
	trajet, err := uc.trajets.ParIdentifiant(ctx, trajetID)
	if err != nil {
		return nil, err
	}
	if trajet.Statut != domain.TrajetTermine {
		return nil, domain.ErrTrajetNonTermine
	}
	if acteur != trajet.Conducteur {
		ok, err := participe(ctx, uc.reservations, acteur, trajetID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, domain.ErrNonParticipant
		}
	}
	return uc.evaluations.ParTrajet(ctx, trajetID)
}
