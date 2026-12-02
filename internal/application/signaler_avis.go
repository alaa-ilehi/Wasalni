package application

import (
	"context"
	"strings"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// SignalerAvis : un utilisateur connecté signale un avis inapproprié (AV5).
// Tout utilisateur authentifié peut signaler ; l'avis reste publié, le signalement sert à la modération.
type SignalerAvis struct {
	signalements domain.SignalementRepository
}

func NouveauSignalerAvis(signalements domain.SignalementRepository) SignalerAvis {
	return SignalerAvis{signalements: signalements}
}

// Executer valide le motif puis délègue au dépôt l'existence de l'avis et l'unicité du signalement.
func (uc SignalerAvis) Executer(ctx context.Context, auteur, avis, motif string) (domain.Signalement, error) {
	signalement := domain.Signalement{Avis: avis, Auteur: auteur, Motif: strings.TrimSpace(motif)}
	if err := signalement.Valider(); err != nil {
		return domain.Signalement{}, err
	}
	return uc.signalements.Enregistrer(ctx, signalement)
}
