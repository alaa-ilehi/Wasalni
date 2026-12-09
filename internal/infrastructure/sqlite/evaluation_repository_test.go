package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/domain"
	"github.com/alaa-ilehi/wasalni/internal/infrastructure/sqlite"
)

func baseEvaluation(t *testing.T) (*sql.DB, *sqlite.EvaluationRepository) {
	t.Helper()
	db, err := sqlite.Ouvrir(context.Background(), filepath.Join(t.TempDir(), "evaluations.db"))
	if err != nil {
		t.Fatalf("ouverture de la base : %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`INSERT INTO rides (id, driver, origin, destination, departure,
seats_total, seats_available, price, status)
VALUES ('t1', 'alice', 'Lyon', 'Grenoble', '2026-12-01T08:30:00Z', 3, 2, 12.5, 'COMPLETED')`); err != nil {
		t.Fatalf("création du trajet : %v", err)
	}
	return db, sqlite.NouveauEvaluationRepository(db)
}

func TestEnregistrerUneEvaluationEtCalculerLaMoyenne(t *testing.T) {
	ctx := context.Background()
	_, depot := baseEvaluation(t)

	evaluation, err := depot.Enregistrer(ctx, domain.Evaluation{
		Trajet: "t1", Evaluateur: "bob", Cible: "alice", Note: 4, Commentaire: "ponctuel",
	})
	if err != nil {
		t.Fatalf("enregistrement : %v", err)
	}
	if evaluation.Identifiant == "" || evaluation.CreeLe.IsZero() {
		t.Errorf("évaluation retournée incomplète : %+v", evaluation)
	}

	if _, err := depot.Enregistrer(ctx, domain.Evaluation{
		Trajet: "t1", Evaluateur: "bob", Cible: "alice", Note: 5,
	}); !errors.Is(err, domain.ErrEvaluationDejaFaite) {
		t.Fatalf("doublon : erreur = %v, attendu ErrEvaluationDejaFaite", err)
	}

	if _, err := depot.Enregistrer(ctx, domain.Evaluation{
		Trajet: "t1", Evaluateur: "carol", Cible: "alice", Note: 5,
	}); err != nil {
		t.Fatalf("deuxième évaluation : %v", err)
	}
	moyenne, nombre, err := depot.Moyenne(ctx, "alice")
	if err != nil {
		t.Fatalf("moyenne : %v", err)
	}
	if moyenne != 4.5 || nombre != 2 {
		t.Errorf("moyenne = %.1f sur %d notes, attendu 4.5 sur 2", moyenne, nombre)
	}

	if _, err := depot.Enregistrer(ctx, domain.Evaluation{
		Trajet: "t1", Evaluateur: "dave", Cible: "alice", Note: 4,
	}); err != nil {
		t.Fatalf("troisième évaluation : %v", err)
	}
	moyenne, nombre, err = depot.Moyenne(ctx, "alice")
	if err != nil {
		t.Fatalf("moyenne après arrondi : %v", err)
	}
	if moyenne != 4.3 || nombre != 3 {
		t.Errorf("moyenne = %.1f sur %d notes, attendu 4.3 sur 3", moyenne, nombre)
	}
}

func TestMoyenneSansEvaluation(t *testing.T) {
	ctx := context.Background()
	_, depot := baseEvaluation(t)

	moyenne, nombre, err := depot.Moyenne(ctx, "personne")
	if err != nil {
		t.Fatalf("moyenne : %v", err)
	}
	if moyenne != 0 || nombre != 0 {
		t.Errorf("moyenne = %.1f sur %d notes, attendu 0 sur 0", moyenne, nombre)
	}
}

func TestParTrajetTrieParDatePuisIdentifiant(t *testing.T) {
	ctx := context.Background()
	db, depot := baseEvaluation(t)
	if _, err := db.Exec(`INSERT INTO rides (id, driver, origin, destination, departure,
seats_total, seats_available, price, status)
VALUES ('t2', 'alice', 'Lyon', 'Grenoble', '2026-12-02T08:30:00Z', 3, 2, 12.5, 'COMPLETED')`); err != nil {
		t.Fatalf("création du trajet secondaire : %v", err)
	}
	const insertion = `
INSERT INTO ratings (id, ride_id, evaluator, target, score, comment, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`
	for _, evaluation := range []struct {
		id, rideID, evaluator, target, comment, createdAt string
		score                                             int
	}{
		{"a", "t1", "bob", "alice", "ancien identifiant", "2026-12-01T10:00:00Z", 4},
		{"z", "t1", "carol", "alice", "identifiant supérieur", "2026-12-01T10:00:00Z", 5},
		{"old", "t1", "dave", "alice", "", "2026-12-01T09:00:00Z", 3},
		{"other", "t2", "erin", "alice", "", "2026-12-01T11:00:00Z", 2},
	} {
		if _, err := db.Exec(insertion, evaluation.id, evaluation.rideID, evaluation.evaluator,
			evaluation.target, evaluation.score, evaluation.comment, evaluation.createdAt); err != nil {
			t.Fatalf("insertion de %s : %v", evaluation.id, err)
		}
	}

	evaluations, err := depot.ParTrajet(ctx, "t1")
	if err != nil {
		t.Fatalf("lecture des évaluations : %v", err)
	}
	if len(evaluations) != 3 {
		t.Fatalf("nombre d'évaluations = %d, attendu 3 (%+v)", len(evaluations), evaluations)
	}
	for i, identifiant := range []string{"z", "a", "old"} {
		if evaluations[i].Identifiant != identifiant {
			t.Errorf("évaluation %d = %q, attendu %q", i, evaluations[i].Identifiant, identifiant)
		}
		if evaluations[i].Trajet != "t1" {
			t.Errorf("trajet de l'évaluation %q = %q, attendu t1", identifiant, evaluations[i].Trajet)
		}
	}
	if evaluations[0].Evaluateur != "carol" || evaluations[0].Cible != "alice" ||
		evaluations[0].Note != 5 || evaluations[0].Commentaire != "identifiant supérieur" ||
		evaluations[0].CreeLe.IsZero() {
		t.Errorf("évaluation décodée incomplète : %+v", evaluations[0])
	}
	if evaluations[2].Commentaire != "" {
		t.Errorf("commentaire absent = %q, attendu vide", evaluations[2].Commentaire)
	}
}

func TestParTrajetSansAvisRendUneListeVide(t *testing.T) {
	_, depot := baseEvaluation(t)

	evaluations, err := depot.ParTrajet(context.Background(), "t1")
	if err != nil {
		t.Fatalf("lecture des évaluations : %v", err)
	}
	if evaluations == nil || len(evaluations) != 0 {
		t.Errorf("évaluations = %#v, attendu une liste vide non nulle", evaluations)
	}
}
