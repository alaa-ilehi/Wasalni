package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// EvaluationRepository : adaptateur SQLite du port domain.EvaluationRepository (UC6).
type EvaluationRepository struct {
	db *sql.DB
}

func NouveauEvaluationRepository(db *sql.DB) *EvaluationRepository {
	return &EvaluationRepository{db: db}
}

// Enregistrer insère l'évaluation. L'index unique porte l'interdiction du doublon :
// aucune lecture préalable n'est nécessaire, y compris sous appels simultanés.
func (r *EvaluationRepository) Enregistrer(ctx context.Context, evaluation domain.Evaluation) (domain.Evaluation, error) {
	identifiant, err := nouvelIdentifiant()
	if err != nil {
		return domain.Evaluation{}, err
	}

	const requete = `
INSERT INTO ratings (id, ride_id, evaluator, target, score, comment)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING created_at`
	var commentaire any
	if evaluation.Commentaire != "" {
		commentaire = evaluation.Commentaire
	}
	var creeLe string
	err = r.db.QueryRowContext(ctx, requete,
		identifiant, evaluation.Trajet, evaluation.Evaluateur, evaluation.Cible,
		evaluation.Note, commentaire).Scan(&creeLe)
	if err != nil {
		if estViolationUnique(err) {
			return domain.Evaluation{}, domain.ErrEvaluationDejaFaite
		}
		return domain.Evaluation{}, fmt.Errorf("écriture de l'évaluation : %w", err)
	}
	horodatage, err := time.Parse(formatHorodatage, creeLe)
	if err != nil {
		return domain.Evaluation{}, fmt.Errorf("horodatage de création illisible %q : %w", creeLe, err)
	}
	evaluation.Identifiant = identifiant
	evaluation.CreeLe = horodatage
	return evaluation, nil
}

// limiteAvisParDefaut : taille d'une page d'avis quand le client ne demande pas de limite.
const limiteAvisParDefaut = 50

// ParCible liste les avis reçus par un utilisateur, du plus récent au plus ancien (AV3).
// Le curseur est celui de la recherche : base64url de <horodatage>|<identifiant> ; la page suivante
// rend les avis strictement plus anciens que le dernier avis de la page précédente.
func (r *EvaluationRepository) ParCible(ctx context.Context, cible string, limite int, avant string) (domain.PageEvaluations, error) {
	if limite <= 0 {
		limite = limiteAvisParDefaut
	}
	requete := `
SELECT id, ride_id, evaluator, target, score, comment, created_at
FROM ratings WHERE target = ?`
	arguments := []any{cible}
	if avant != "" {
		horodatage, identifiant, err := decoderCurseur(avant)
		if err != nil {
			return domain.PageEvaluations{}, err
		}
		if _, err := time.Parse(time.RFC3339, horodatage); err != nil {
			return domain.PageEvaluations{}, domain.ErrCurseurInvalide
		}
		requete += ` AND (created_at < ? OR (created_at = ? AND id < ?))`
		arguments = append(arguments, horodatage, horodatage, identifiant)
	}
	// Une ligne de plus que demandé : sa présence dit s'il reste une page, sans requête de comptage.
	requete += ` ORDER BY created_at DESC, id DESC LIMIT ?`
	arguments = append(arguments, limite+1)

	rows, err := r.db.QueryContext(ctx, requete, arguments...)
	if err != nil {
		return domain.PageEvaluations{}, fmt.Errorf("lecture des avis reçus : %w", err)
	}
	defer rows.Close()

	evaluations := []domain.Evaluation{}
	for rows.Next() {
		var (
			evaluation  domain.Evaluation
			commentaire sql.NullString
			creeLe      string
		)
		if err := rows.Scan(&evaluation.Identifiant, &evaluation.Trajet, &evaluation.Evaluateur,
			&evaluation.Cible, &evaluation.Note, &commentaire, &creeLe); err != nil {
			return domain.PageEvaluations{}, fmt.Errorf("lecture d'un avis : %w", err)
		}
		evaluation.Commentaire = commentaire.String
		evaluation.CreeLe, err = time.Parse(formatHorodatage, creeLe)
		if err != nil {
			return domain.PageEvaluations{}, fmt.Errorf("horodatage d'avis illisible %q : %w", creeLe, err)
		}
		evaluations = append(evaluations, evaluation)
	}
	if err := rows.Err(); err != nil {
		return domain.PageEvaluations{}, fmt.Errorf("lecture des avis reçus : %w", err)
	}

	page := domain.PageEvaluations{Evaluations: evaluations}
	if len(evaluations) > limite {
		page.Evaluations = evaluations[:limite]
		dernier := page.Evaluations[limite-1]
		page.CurseurSuivant = encoderCurseur(dernier.CreeLe, dernier.Identifiant)
	}
	return page, nil
}

// Moyenne renvoie la note reçue arrondie à une décimale et le nombre d'évaluations.
// Sans évaluation, le compteur vaut zéro et UC7 affiche une note absente.
func (r *EvaluationRepository) Moyenne(ctx context.Context, identifiant string) (float64, int, error) {
	const requete = `SELECT AVG(score), COUNT(*) FROM ratings WHERE target = ?`
	var (
		moyenne sql.NullFloat64
		nombre  int
	)
	if err := r.db.QueryRowContext(ctx, requete, identifiant).Scan(&moyenne, &nombre); err != nil {
		return 0, 0, fmt.Errorf("lecture de la note moyenne : %w", err)
	}
	if nombre == 0 {
		return 0, 0, nil
	}
	return math.Round(moyenne.Float64*10) / 10, nombre, nil
}

// ParTrajet liste les évaluations du trajet, de la plus récente à la plus ancienne.
func (r *EvaluationRepository) ParTrajet(ctx context.Context, trajetID string) ([]domain.Evaluation, error) {
	const requete = `
SELECT id, ride_id, evaluator, target, score, comment, created_at
FROM ratings
WHERE ride_id = ?
ORDER BY created_at DESC, id DESC`
	lignes, err := r.db.QueryContext(ctx, requete, trajetID)
	if err != nil {
		return nil, fmt.Errorf("lecture des évaluations du trajet : %w", err)
	}
	defer lignes.Close()

	evaluations := make([]domain.Evaluation, 0)
	for lignes.Next() {
		var (
			evaluation  domain.Evaluation
			commentaire sql.NullString
			creeLe      string
		)
		if err := lignes.Scan(
			&evaluation.Identifiant,
			&evaluation.Trajet,
			&evaluation.Evaluateur,
			&evaluation.Cible,
			&evaluation.Note,
			&commentaire,
			&creeLe,
		); err != nil {
			return nil, fmt.Errorf("lecture d'une évaluation du trajet : %w", err)
		}
		horodatage, err := time.Parse(formatHorodatage, creeLe)
		if err != nil {
			return nil, fmt.Errorf("horodatage d'évaluation illisible %q : %w", creeLe, err)
		}
		evaluation.Commentaire = commentaire.String
		evaluation.CreeLe = horodatage
		evaluations = append(evaluations, evaluation)
	}
	if err := lignes.Err(); err != nil {
		return nil, fmt.Errorf("parcours des évaluations du trajet : %w", err)
	}
	return evaluations, nil
}
