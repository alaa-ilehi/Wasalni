package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

func TestMessageValider(t *testing.T) {
	base := domain.Message{
		Trajet:       "t1",
		Expediteur:   "bob",
		Destinataire: "alice",
		Contenu:      "Je suis devant la gare.",
	}
	cas := []struct {
		libelle  string
		modifier func(*domain.Message)
		attendu  error
	}{
		{"valide", func(*domain.Message) {}, nil},
		{"trajet absent", func(m *domain.Message) { m.Trajet = "" }, domain.ErrMessageInvalide},
		{"expéditeur absent", func(m *domain.Message) { m.Expediteur = "" }, domain.ErrMessageInvalide},
		{"destinataire absent", func(m *domain.Message) { m.Destinataire = "" }, domain.ErrMessageInvalide},
		{"auto-message", func(m *domain.Message) { m.Destinataire = "bob" }, domain.ErrMessageInvalide},
		{"contenu vide", func(m *domain.Message) { m.Contenu = "   " }, domain.ErrMessageInvalide},
		{"contenu trop long", func(m *domain.Message) {
			m.Contenu = strings.Repeat("x", domain.MessageLongueurMax+1)
		}, domain.ErrMessageInvalide},
	}
	for _, c := range cas {
		t.Run(c.libelle, func(t *testing.T) {
			message := base
			c.modifier(&message)
			err := message.Valider()
			if !errors.Is(err, c.attendu) {
				t.Fatalf("erreur = %v, attendu %v", err, c.attendu)
			}
		})
	}
}
