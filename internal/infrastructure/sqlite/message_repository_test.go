package sqlite_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/domain"
	"github.com/alaa-ilehi/wasalni/internal/infrastructure/sqlite"
)

func baseMessage(t *testing.T) (*sql.DB, *sqlite.MessageRepository) {
	t.Helper()
	db, err := sqlite.Ouvrir(context.Background(), filepath.Join(t.TempDir(), "messages.db"))
	if err != nil {
		t.Fatalf("ouverture de la base : %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`INSERT INTO rides (id, driver, origin, destination, departure,
seats_total, seats_available, price)
VALUES ('t1', 'alice', 'Lyon', 'Grenoble', '2026-12-01T08:30:00Z', 3, 2, 12.5)`); err != nil {
		t.Fatalf("création du trajet : %v", err)
	}
	return db, sqlite.NouveauMessageRepository(db)
}

func TestEnregistrerUnMessageEtLireLeFil(t *testing.T) {
	ctx := context.Background()
	_, depot := baseMessage(t)

	message, err := depot.Enregistrer(ctx, domain.Message{
		Trajet:       "t1",
		Expediteur:   "bob",
		Destinataire: "alice",
		Contenu:      "Je suis devant la gare.",
	})
	if err != nil {
		t.Fatalf("enregistrement : %v", err)
	}
	if message.Identifiant == "" || message.CreeLe.IsZero() {
		t.Errorf("message retourné incomplet : %+v", message)
	}

	for _, couple := range [][2]string{{"alice", "bob"}, {"bob", "alice"}} {
		existe, err := depot.ExisteEntre(ctx, "t1", couple[0], couple[1])
		if err != nil {
			t.Fatalf("lecture du fil %v : %v", couple, err)
		}
		if !existe {
			t.Errorf("fil %v introuvable", couple)
		}
	}

	existe, err := depot.ExisteEntre(ctx, "t1", "alice", "carol")
	if err != nil {
		t.Fatalf("lecture d'un autre fil : %v", err)
	}
	if existe {
		t.Error("un fil entre alice et carol ne devrait pas exister")
	}

	existe, err = depot.ExisteEntre(ctx, "t2", "alice", "bob")
	if err != nil {
		t.Fatalf("lecture d'un autre trajet : %v", err)
	}
	if existe {
		t.Error("le fil ne devrait pas exister sur un autre trajet")
	}
}

func TestExisteEntreSansMessage(t *testing.T) {
	ctx := context.Background()
	_, depot := baseMessage(t)

	existe, err := depot.ExisteEntre(ctx, "t1", "alice", "bob")
	if err != nil {
		t.Fatalf("lecture du fil : %v", err)
	}
	if existe {
		t.Error("aucun message ne devrait exister")
	}
}

func TestParFilTrieLesDeuxSensEtRendUneSliceVide(t *testing.T) {
	ctx := context.Background()
	db, depot := baseMessage(t)
	if _, err := db.Exec(`INSERT INTO rides (id, driver, origin, destination, departure,
seats_total, seats_available, price)
VALUES ('t2', 'alice', 'Lyon', 'Grenoble', '2026-12-02T08:30:00Z', 3, 3, 12.5)`); err != nil {
		t.Fatalf("création du second trajet : %v", err)
	}
	for _, message := range []struct {
		id, ride, sender, recipient, content, created string
	}{
		{"m2", "t1", "alice", "bob", "deux", "2026-12-01T10:00:00Z"},
		{"m1", "t1", "bob", "alice", "un", "2026-12-01T09:00:00Z"},
		{"m3", "t2", "bob", "alice", "autre trajet", "2026-12-01T08:00:00Z"},
	} {
		if _, err := db.Exec(`INSERT INTO messages (id, ride_id, sender, recipient, content, created_at)
VALUES (?, ?, ?, ?, ?, ?)`, message.id, message.ride, message.sender, message.recipient,
			message.content, message.created); err != nil {
			t.Fatalf("création du message %s : %v", message.id, err)
		}
	}

	page, err := depot.ParFil(ctx, "t1", "alice", "bob", domain.CriteresFil{})
	if err != nil {
		t.Fatalf("lecture du fil : %v", err)
	}
	fil := page.Messages
	if len(fil) != 2 || fil[0].Identifiant != "m1" || fil[1].Identifiant != "m2" {
		t.Fatalf("fil = %+v, attendu m1 puis m2", fil)
	}

	vide, err := depot.ParFil(ctx, "t1", "alice", "carol", domain.CriteresFil{})
	if err != nil {
		t.Fatalf("lecture d'un fil vide : %v", err)
	}
	if vide.Messages == nil || len(vide.Messages) != 0 {
		t.Fatalf("fil vide = %#v, attendu une slice vide non-nil", vide.Messages)
	}
}
