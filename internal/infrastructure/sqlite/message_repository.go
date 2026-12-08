package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// MessageRepository : adaptateur SQLite du port domain.MessageRepository (UC14).
type MessageRepository struct {
	db *sql.DB
}

func NouveauMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// Enregistrer insère le message et rend l'enregistrement créé, identifiant et horodatage compris.
func (r *MessageRepository) Enregistrer(ctx context.Context, message domain.Message) (domain.Message, error) {
	identifiant, err := nouvelIdentifiant()
	if err != nil {
		return domain.Message{}, err
	}

	const requete = `
INSERT INTO messages (id, ride_id, sender, recipient, content)
VALUES (?, ?, ?, ?, ?)
RETURNING created_at`
	var creeLe string
	if err := r.db.QueryRowContext(ctx, requete,
		identifiant,
		message.Trajet,
		message.Expediteur,
		message.Destinataire,
		message.Contenu,
	).Scan(&creeLe); err != nil {
		return domain.Message{}, fmt.Errorf("écriture du message : %w", err)
	}

	horodatage, err := time.Parse(formatHorodatage, creeLe)
	if err != nil {
		return domain.Message{}, fmt.Errorf("horodatage de création illisible %q : %w", creeLe, err)
	}
	message.Identifiant = identifiant
	message.CreeLe = horodatage
	return message, nil
}

// requeteExisteEntre : recherche d'au moins un message dans un sens ou dans l'autre.
const requeteExisteEntre = `
SELECT EXISTS(
    SELECT 1 FROM messages
    WHERE ride_id = ?
      AND ((sender = ? AND recipient = ?) OR (sender = ? AND recipient = ?))
)`

// ExisteEntre dit si un message a déjà été échangé entre les deux utilisateurs sur ce trajet.
// Le fil est le même dans les deux sens : conducteur → passager et passager → conducteur.
func (r *MessageRepository) ExisteEntre(ctx context.Context, trajet, premier, second string) (bool, error) {
	var existe int
	if err := r.db.QueryRowContext(ctx, requeteExisteEntre,
		trajet, premier, second, second, premier,
	).Scan(&existe); err != nil {
		return false, fmt.Errorf("lecture du fil : %w", err)
	}
	return existe == 1, nil
}

const requeteParFil = `
SELECT id, ride_id, sender, recipient, content, created_at
FROM messages
WHERE ride_id = ?
  AND ((sender = ? AND recipient = ?) OR (sender = ? AND recipient = ?))
ORDER BY created_at ASC, id ASC`

// ParFil lit les deux sens d'un fil. La slice vide est non-nil quand aucun message n'existe.
func (r *MessageRepository) ParFil(ctx context.Context, trajet, premier, second string) ([]domain.Message, error) {
	lignes, err := r.db.QueryContext(ctx, requeteParFil,
		trajet, premier, second, second, premier)
	if err != nil {
		return nil, fmt.Errorf("lecture du fil : %w", err)
	}
	defer func() { _ = lignes.Close() }()

	messages := make([]domain.Message, 0)
	for lignes.Next() {
		var message domain.Message
		var creeLe string
		if err := lignes.Scan(
			&message.Identifiant,
			&message.Trajet,
			&message.Expediteur,
			&message.Destinataire,
			&message.Contenu,
			&creeLe,
		); err != nil {
			return nil, fmt.Errorf("lecture d'un message du fil : %w", err)
		}
		if message.CreeLe, err = time.Parse(formatHorodatage, creeLe); err != nil {
			return nil, fmt.Errorf("horodatage de message illisible %q : %w", creeLe, err)
		}
		messages = append(messages, message)
	}
	if err := lignes.Err(); err != nil {
		return nil, fmt.Errorf("lecture du fil : %w", err)
	}
	return messages, nil
}
