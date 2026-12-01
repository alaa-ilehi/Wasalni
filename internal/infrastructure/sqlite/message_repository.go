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
ORDER BY created_at DESC, id DESC
LIMIT ?`

const requeteParFilAvant = `
SELECT id, ride_id, sender, recipient, content, created_at
FROM messages
WHERE ride_id = ?
  AND ((sender = ? AND recipient = ?) OR (sender = ? AND recipient = ?))
  AND (created_at < ? OR (created_at = ? AND id < ?))
ORDER BY created_at DESC, id DESC
LIMIT ?`

// ParFil lit une page des deux sens d'un fil, la plus récente d'abord avant de la rendre chronologiquement.
func (r *MessageRepository) ParFil(
	ctx context.Context,
	trajet, premier, second string,
	limite int,
	avant string,
) (domain.PageMessages, error) {
	if limite < 0 {
		return domain.PageMessages{}, domain.ErrMessageInvalide
	}
	if limite == 0 {
		limite = domain.LimiteMessagesParDefaut
	}
	if limite > domain.LimiteMessagesMax {
		return domain.PageMessages{}, domain.ErrMessageInvalide
	}

	requete := requeteParFil
	arguments := []any{trajet, premier, second, second, premier}
	if avant != "" {
		horodatage, identifiant, err := decoderCurseur(avant)
		if err != nil {
			return domain.PageMessages{}, err
		}
		instante, err := time.Parse(time.RFC3339, horodatage)
		if err != nil {
			return domain.PageMessages{}, domain.ErrCurseurInvalide
		}
		horodatage = instante.UTC().Format(formatHorodatage)
		requete = requeteParFilAvant
		arguments = append(arguments, horodatage, horodatage, identifiant)
	}
	arguments = append(arguments, limite+1)

	lignes, err := r.db.QueryContext(ctx, requete, arguments...)
	if err != nil {
		return domain.PageMessages{}, fmt.Errorf("lecture du fil : %w", err)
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
			return domain.PageMessages{}, fmt.Errorf("lecture d'un message du fil : %w", err)
		}
		if message.CreeLe, err = time.Parse(formatHorodatage, creeLe); err != nil {
			return domain.PageMessages{}, fmt.Errorf("horodatage de message illisible %q : %w", creeLe, err)
		}
		messages = append(messages, message)
	}
	if err := lignes.Err(); err != nil {
		return domain.PageMessages{}, fmt.Errorf("lecture du fil : %w", err)
	}

	page := domain.PageMessages{Messages: messages}
	if len(messages) > limite {
		page.Messages = messages[:limite]
		plusAncien := page.Messages[limite-1]
		page.CurseurSuivant = encoderCurseur(plusAncien.CreeLe, plusAncien.Identifiant)
	}
	for gauche, droite := 0, len(page.Messages)-1; gauche < droite; gauche, droite = gauche+1, droite-1 {
		page.Messages[gauche], page.Messages[droite] = page.Messages[droite], page.Messages[gauche]
	}
	return page, nil
}
