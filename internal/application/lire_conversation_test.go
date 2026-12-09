package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/application"
	"github.com/alaa-ilehi/wasalni/internal/domain"
)

type identitesConversation map[string]domain.Credential

func (i identitesConversation) Enregistrer(_ context.Context, credential domain.Credential) error {
	i[credential.Identifiant] = credential
	return nil
}

func (i identitesConversation) ParIdentifiant(_ context.Context, identifiant string) (domain.Credential, error) {
	credential, ok := i[identifiant]
	if !ok {
		return domain.Credential{}, domain.ErrIdentifiantsInvalides
	}
	return credential, nil
}

func lireConversationDeTest() (application.LireConversation, *reservationsFausses, *messagesFaux) {
	_, _, reservations, messages := bancMessage()
	trajets := trajetsDuBanc()
	identites := identitesConversation{
		"alice": {Identifiant: "alice"},
		"bob":   {Identifiant: "bob"},
		"carol": {Identifiant: "carol"},
	}
	return application.NouveauLireConversation(trajets, reservations, messages, identites),
		reservations, messages
}

func TestLireConversationPassagerEtConducteur(t *testing.T) {
	uc, _, messages := lireConversationDeTest()
	messages.couples["t1|alice|bob"] = true
	messages.fils["t1|bob|alice"] = []domain.Message{{Identifiant: "m1", Expediteur: "bob", Destinataire: "alice"}}

	page, err := uc.Executer(context.Background(), "bob", "t1", "alice", domain.CriteresFil{})
	if err != nil {
		t.Fatalf("lecture par le passager : %v", err)
	}
	if len(page.Messages) != 1 || page.Messages[0].Identifiant != "m1" {
		t.Fatalf("fil = %+v", page.Messages)
	}

	page, err = uc.Executer(context.Background(), "alice", "t1", "bob", domain.CriteresFil{})
	if err != nil {
		t.Fatalf("lecture par le conducteur : %v", err)
	}
	if len(page.Messages) != 1 || page.Messages[0].Identifiant != "m1" {
		t.Fatalf("fil = %+v", page.Messages)
	}
}

func TestLireConversationAutoriseFilExistantSansReservation(t *testing.T) {
	uc, reservations, messages := lireConversationDeTest()
	reservations.creees = nil
	messages.couples["t1|alice|carol"] = true

	if _, err := uc.Executer(context.Background(), "alice", "t1", "carol", domain.CriteresFil{}); err != nil {
		t.Fatalf("lecture d'un fil existant : %v", err)
	}
}

func TestLireConversationRefuseSaisieEtAccesHorsFil(t *testing.T) {
	uc, _, messages := lireConversationDeTest()
	cas := []struct {
		nom           string
		acteur        string
		trajet        string
		correspondant string
		attendu       error
	}{
		{"identité absente", "", "t1", "alice", application.ErrIdentiteManquante},
		{"correspondant absent", "bob", "t1", "", domain.ErrMessageInvalide},
		{"auto conversation", "bob", "t1", "bob", domain.ErrMessageInvalide},
		{"trajet inconnu", "bob", "absent", "alice", domain.ErrTrajetIntrouvable},
		{"correspondant inconnu", "alice", "t1", "inconnu", domain.ErrProfilIntrouvable},
		{"tiers", "carol", "t1", "alice", domain.ErrFilNonAutorise},
		{"passager vers un autre passager", "bob", "t1", "carol", domain.ErrFilNonAutorise},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			_, err := uc.Executer(context.Background(), c.acteur, c.trajet, c.correspondant, domain.CriteresFil{})
			if !errors.Is(err, c.attendu) {
				t.Fatalf("erreur = %v, attendu %v", err, c.attendu)
			}
		})
	}

	messages.erreur = errors.New("base indisponible")
	if _, err := uc.Executer(context.Background(), "bob", "t1", "alice", domain.CriteresFil{}); err == nil ||
		!errors.Is(err, messages.erreur) {
		t.Fatalf("erreur dépôt = %v, attendu l'erreur de lecture", err)
	}
}
