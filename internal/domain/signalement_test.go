package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/domain"
)

func TestSignalementValider(t *testing.T) {
	valide := domain.Signalement{Avis: "avis-1", Auteur: "bob", Motif: "propos insultants"}
	if err := valide.Valider(); err != nil {
		t.Fatalf("signalement valide refusé : %v", err)
	}
	limite := valide
	limite.Motif = strings.Repeat("é", domain.MotifLongueurMax)
	if err := limite.Valider(); err != nil {
		t.Errorf("motif de %d caractères refusé : %v", domain.MotifLongueurMax, err)
	}

	for nom, s := range map[string]domain.Signalement{
		"sans avis":       {Auteur: "bob", Motif: "spam"},
		"sans auteur":     {Avis: "avis-1", Motif: "spam"},
		"motif vide":      {Avis: "avis-1", Auteur: "bob"},
		"motif blanc":     {Avis: "avis-1", Auteur: "bob", Motif: "  \n\t "},
		"motif trop long": {Avis: "avis-1", Auteur: "bob", Motif: strings.Repeat("a", domain.MotifLongueurMax+1)},
	} {
		if err := s.Valider(); !errors.Is(err, domain.ErrSignalementInvalide) {
			t.Errorf("%s : erreur = %v, attendu ErrSignalementInvalide", nom, err)
		}
	}
}
