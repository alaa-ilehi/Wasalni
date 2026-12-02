package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// SignalementRepository : adaptateur SQLite du port domain.SignalementRepository (AV5).
type SignalementRepository struct {
	db *sql.DB
}

func NouveauSignalementRepository(db *sql.DB) *SignalementRepository {
	return &SignalementRepository{db: db}
}

// Enregistrer insère le signalement en une seule requête : l'INSERT … SELECT ne produit aucune ligne
// si l'avis n'existe pas, et l'index unique (avis, auteur) refuse le doublon, y compris sous appels
// simultanés. L'avis signalé n'est jamais modifié.
func (r *SignalementRepository) Enregistrer(ctx context.Context, signalement domain.Signalement) (domain.Signalement, error) {
	identifiant, err := nouvelIdentifiant()
	if err != nil {
		return domain.Signalement{}, err
	}

	const requete = `
INSERT INTO review_reports (id, rating_id, reporter, reason)
SELECT ?, id, ?, ? FROM ratings WHERE id = ?
RETURNING created_at`
	var creeLe string
	err = r.db.QueryRowContext(ctx, requete,
		identifiant, signalement.Auteur, signalement.Motif, signalement.Avis).Scan(&creeLe)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return domain.Signalement{}, domain.ErrAvisIntrouvable
	case err != nil && estViolationUnique(err):
		return domain.Signalement{}, domain.ErrSignalementDejaFait
	case err != nil:
		return domain.Signalement{}, fmt.Errorf("écriture du signalement : %w", err)
	}
	horodatage, err := time.Parse(formatHorodatage, creeLe)
	if err != nil {
		return domain.Signalement{}, fmt.Errorf("horodatage de signalement illisible %q : %w", creeLe, err)
	}
	signalement.Identifiant = identifiant
	signalement.CreeLe = horodatage
	return signalement, nil
}
