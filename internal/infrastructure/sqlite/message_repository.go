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
  AND ((sender = ? AND recipient = ?) OR (sender = ? AND recipient = ?))`

// clauseAvantFil : keyset sur (created_at, id). Le SELECT étant décroissant, « avant » veut dire plus ancien.
const clauseAvantFil = `
  AND (created_at < ? OR (created_at = ? AND id < ?))`

const finParFil = `
ORDER BY created_at DESC, id DESC
LIMIT ?`

// ParFil lit les deux sens d'un fil, une page à la fois. Sans curseur, la page est la plus récente ;
// avec Avant, elle précède ce curseur. Les messages sont rendus du plus ancien au plus récent, sans
// doublon ni trou, et la slice vide est non-nil quand aucun message n'existe.
func (r *MessageRepository) ParFil(ctx context.Context, trajet, premier, second string, criteres domain.CriteresFil) (domain.PageMessages, error) {
	limite := criteres.Limite
	if limite <= 0 {
		limite = domain.LimiteFilParDefaut
	}
	if limite > domain.LimiteFilMax {
		limite = domain.LimiteFilMax
	}
	requete := requeteParFil
	arguments := []any{trajet, premier, second, second, premier}
	if criteres.Avant != "" {
		creeLe, identifiant, err := decoderCurseur(criteres.Avant)
		if err != nil {
			return domain.PageMessages{}, err
		}
		requete += clauseAvantFil
		arguments = append(arguments, creeLe, creeLe, identifiant)
	}
	// Une ligne de plus que demandé : sa présence dit s'il reste des messages plus anciens.
	requete += finParFil
	arguments = append(arguments, limite+1)

	lignes, err := r.db.QueryContext(ctx, requete, arguments...)
	if err != nil {
		return domain.PageMessages{}, fmt.Errorf("lecture du fil : %w", err)
	}
	defer func() { _ = lignes.Close() }()

	recents := make([]domain.Message, 0)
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
		recents = append(recents, message)
	}
	if err := lignes.Err(); err != nil {
		return domain.PageMessages{}, fmt.Errorf("lecture du fil : %w", err)
	}

	page := domain.PageMessages{Messages: recents}
	if len(recents) > limite {
		page.Messages = recents[:limite]
		plusAncien := page.Messages[limite-1]
		page.CurseurSuivant = encoderCurseur(plusAncien.CreeLe, plusAncien.Identifiant)
	}
	// Le SELECT est décroissant pour prendre les plus récents ; l'API rend le fil chronologique.
	for i, j := 0, len(page.Messages)-1; i < j; i, j = i+1, j-1 {
		page.Messages[i], page.Messages[j] = page.Messages[j], page.Messages[i]
	}
	return page, nil
}
