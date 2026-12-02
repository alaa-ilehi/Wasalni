package application

import (
	"context"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// AvisRecus : moyenne et avis reçus par un utilisateur (AV2, extension de UC6).
// Moyenne vaut nil quand aucune note n'a été reçue : zéro signifierait une mauvaise note (ADR 0010).
type AvisRecus struct {
	Moyenne *float64
	Nombre  int
	Page    domain.PageEvaluations
}

// VoirAvisRecus : lecture des avis reçus, pour aider un passager à décider avant de réserver.
type VoirAvisRecus struct {
	profils     domain.ProfilRepository
	evaluations domain.EvaluationRepository
}

func NouveauVoirAvisRecus(
	profils domain.ProfilRepository,
	evaluations domain.EvaluationRepository,
) VoirAvisRecus {
	return VoirAvisRecus{profils: profils, evaluations: evaluations}
}

// Executer vérifie d'abord que l'utilisateur existe, puis calcule la moyenne à la lecture (ADR 0010).
// La page d'avis et la moyenne sont lues séparément : la moyenne porte sur toutes les notes, pas sur la page.
// Les avis vont du plus récent au plus ancien ; avant est le curseur rendu par la page précédente (AV3).
func (uc VoirAvisRecus) Executer(ctx context.Context, identifiant string, limite int, avant string) (AvisRecus, error) {
	if _, err := uc.profils.ParIdentifiant(ctx, identifiant); err != nil {
		return AvisRecus{}, err
	}
	moyenne, nombre, err := uc.evaluations.Moyenne(ctx, identifiant)
	if err != nil {
		return AvisRecus{}, err
	}
	page, err := uc.evaluations.ParCible(ctx, identifiant, limite, avant)
	if err != nil {
		return AvisRecus{}, err
	}
	if page.Evaluations == nil {
		page.Evaluations = []domain.Evaluation{}
	}

	resultat := AvisRecus{Nombre: nombre, Page: page}
	if nombre > 0 {
		resultat.Moyenne = &moyenne
	}
	return resultat, nil
}
