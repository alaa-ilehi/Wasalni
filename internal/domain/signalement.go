package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// MotifLongueurMax borne le motif d'un signalement d'avis (AV5).
const MotifLongueurMax = 500

// Erreurs métier du signalement. La correspondance HTTP vit dans l'adaptateur (ADR 0006).
var (
	ErrSignalementInvalide = errors.New("signalement invalide")
	ErrAvisIntrouvable     = errors.New("avis introuvable")
	ErrSignalementDejaFait = errors.New("cet avis a déjà été signalé par cet utilisateur")
)

// Signalement : un utilisateur signale un avis qu'il juge inapproprié (AV5).
// Le signalement ne modifie ni ne supprime l'avis : il est seulement enregistré pour modération.
type Signalement struct {
	Identifiant string
	Avis        string
	Auteur      string
	Motif       string
	CreeLe      time.Time
}

// Valider exige un avis, un auteur et un motif non vide, borné après suppression des espaces.
// L'existence de l'avis et l'unicité du signalement sont vérifiées par le dépôt.
func (s Signalement) Valider() error {
	motif := strings.TrimSpace(s.Motif)
	switch {
	case s.Avis == "" || s.Auteur == "":
		return fmt.Errorf("%w : l'avis et l'auteur sont obligatoires", ErrSignalementInvalide)
	case motif == "":
		return fmt.Errorf("%w : le motif est obligatoire", ErrSignalementInvalide)
	case len([]rune(motif)) > MotifLongueurMax:
		return fmt.Errorf("%w : le motif ne peut pas dépasser %d caractères",
			ErrSignalementInvalide, MotifLongueurMax)
	}
	return nil
}
