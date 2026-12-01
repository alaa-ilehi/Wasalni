package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alaa-ilehi/wasalni/internal/application"
	"github.com/alaa-ilehi/wasalni/internal/domain"
)

// messagesFaux : port MessageRepository en mémoire, avec les fils déjà ouverts.
type messagesFaux struct {
	enregistres []domain.Message
	couples     map[string]bool
	fils        map[string][]domain.Message
	erreur      error
}

type notificateurMessageFaux struct {
	message domain.Message
	appels  int
	erreur  error
}

func (n *notificateurMessageFaux) NotifierMessage(_ context.Context, message domain.Message) error {
	n.message = message
	n.appels++
	return n.erreur
}

func (m *messagesFaux) Enregistrer(_ context.Context, message domain.Message) (domain.Message, error) {
	if m.erreur != nil {
		return domain.Message{}, m.erreur
	}
	message.Identifiant = "msg-1"
	message.CreeLe = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	m.enregistres = append(m.enregistres, message)
	return message, nil
}

func (m *messagesFaux) ExisteEntre(_ context.Context, trajet, premier, second string) (bool, error) {
	if m.erreur != nil {
		return false, m.erreur
	}
	return m.couples[trajet+"|"+premier+"|"+second] || m.couples[trajet+"|"+second+"|"+premier], nil
}

func (m *messagesFaux) ParFil(
	_ context.Context,
	trajet, premier, second string,
	limite int,
	avant string,
) (domain.PageMessages, error) {
	if m.erreur != nil {
		return domain.PageMessages{}, m.erreur
	}
	messages := m.fils[trajet+"|"+premier+"|"+second]
	if messages == nil {
		messages = m.fils[trajet+"|"+second+"|"+premier]
	}
	return domain.PageMessages{Messages: append([]domain.Message{}, messages...)}, nil
}

func bancMessage() (application.EnvoyerMessage, *trajetsFaux, *reservationsFausses, *messagesFaux) {
	trajets := &trajetsFaux{parID: map[string]domain.Trajet{
		"t1": trajetPublie("t1", "alice"),
	}}
	reservations := &reservationsFausses{creees: []domain.Reservation{
		{Trajet: "t1", Passager: "bob", Statut: domain.ReservationActive},
	}}
	messages := &messagesFaux{
		couples: map[string]bool{},
		fils:    map[string][]domain.Message{},
	}
	return application.NouveauEnvoyerMessage(trajets, reservations, messages), trajets, reservations, messages
}

func TestEnvoyerMessagePassagerAuConducteur(t *testing.T) {
	envoyer, _, _, messages := bancMessage()

	message, err := envoyer.Executer(context.Background(), "bob", "t1", "alice", "  Je suis devant la gare.  ")
	if err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if message.Identifiant != "msg-1" || message.Trajet != "t1" ||
		message.Expediteur != "bob" || message.Destinataire != "alice" {
		t.Errorf("message = %+v", message)
	}
	if message.Contenu != "Je suis devant la gare." {
		t.Errorf("contenu = %q, attendu sans espaces de bord", message.Contenu)
	}
	if len(messages.enregistres) != 1 {
		t.Errorf("messages enregistrés = %d, attendu 1", len(messages.enregistres))
	}
}

func TestEnvoyerMessageConducteurAUnPassagerReserve(t *testing.T) {
	envoyer, _, _, messages := bancMessage()

	if _, err := envoyer.Executer(context.Background(), "alice", "t1", "bob", "Je pars dans 5 minutes."); err != nil {
		t.Fatalf("réponse du conducteur : %v", err)
	}
	if len(messages.enregistres) != 1 || messages.enregistres[0].Destinataire != "bob" {
		t.Errorf("messages enregistrés = %+v", messages.enregistres)
	}
}

func TestEnvoyerMessageConducteurAUnFilDejaOuvert(t *testing.T) {
	envoyer, _, _, messages := bancMessage()
	messages.couples["t1|carol|alice"] = true

	if _, err := envoyer.Executer(context.Background(), "alice", "t1", "carol", "Bonjour Carol."); err != nil {
		t.Fatalf("réponse à un fil ouvert : %v", err)
	}
}

func TestEnvoyerMessageRefus(t *testing.T) {
	cas := []struct {
		libelle      string
		expediteur   string
		trajet       string
		destinataire string
		contenu      string
		preparer     func(*reservationsFausses, *messagesFaux)
		attendu      error
	}{
		{
			libelle: "identité absente", expediteur: "", trajet: "t1", destinataire: "alice", contenu: "Bonjour",
			attendu: application.ErrIdentiteManquante,
		},
		{
			libelle: "contenu vide", expediteur: "bob", trajet: "t1", destinataire: "alice", contenu: "   ",
			attendu: domain.ErrMessageInvalide,
		},
		{
			libelle: "contenu trop long", expediteur: "bob", trajet: "t1", destinataire: "alice",
			contenu: strings.Repeat("x", domain.MessageLongueurMax+1), attendu: domain.ErrMessageInvalide,
		},
		{
			libelle: "auto-message", expediteur: "bob", trajet: "t1", destinataire: "bob", contenu: "Bonjour",
			attendu: domain.ErrMessageInvalide,
		},
		{
			libelle: "trajet inconnu", expediteur: "bob", trajet: "inconnu", destinataire: "alice", contenu: "Bonjour",
			attendu: domain.ErrTrajetIntrouvable,
		},
		{
			libelle: "passager vers un autre passager", expediteur: "bob", trajet: "t1", destinataire: "carol",
			contenu: "Bonjour", attendu: domain.ErrFilNonAutorise,
		},
		{
			libelle: "tiers vers le conducteur", expediteur: "carol", trajet: "t1", destinataire: "alice",
			contenu: "Bonjour", attendu: domain.ErrFilNonAutorise,
		},
		{
			libelle: "conducteur vers un inconnu", expediteur: "alice", trajet: "t1", destinataire: "carol",
			contenu: "Bonjour", attendu: domain.ErrFilNonAutorise,
		},
	}

	for _, c := range cas {
		t.Run(c.libelle, func(t *testing.T) {
			envoyer, _, reservations, messages := bancMessage()
			if c.preparer != nil {
				c.preparer(reservations, messages)
			}
			_, err := envoyer.Executer(context.Background(), c.expediteur, c.trajet, c.destinataire, c.contenu)
			if !errors.Is(err, c.attendu) {
				t.Fatalf("erreur = %v, attendu %v", err, c.attendu)
			}
		})
	}
}

func TestEnvoyerMessageNeCachePasUneErreurDeDepot(t *testing.T) {
	envoyer, _, _, messages := bancMessage()
	messages.erreur = errors.New("base indisponible")

	_, err := envoyer.Executer(context.Background(), "bob", "t1", "alice", "Bonjour")
	if err == nil || !strings.Contains(err.Error(), "base indisponible") {
		t.Fatalf("erreur = %v, attendu l'erreur du dépôt", err)
	}
}

func TestEnvoyerMessageNotifieLeMessageEnregistre(t *testing.T) {
	envoyer, _, _, messages := bancMessage()
	notificateur := &notificateurMessageFaux{}
	envoyer = envoyer.AvecNotificateur(notificateur)

	message, err := envoyer.Executer(context.Background(), "bob", "t1", "alice", "Bonjour")
	if err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if notificateur.appels != 1 || notificateur.message != message {
		t.Fatalf("notification = %+v, appels = %d, message retourné = %+v",
			notificateur.message, notificateur.appels, message)
	}
	if len(messages.enregistres) != 1 || notificateur.message.Identifiant != messages.enregistres[0].Identifiant {
		t.Fatalf("notification avant enregistrement : notifications=%+v, enregistrés=%+v",
			notificateur.message, messages.enregistres)
	}
}

func TestEnvoyerMessageNeDefaitPasLEcritureSiNotificationEchoue(t *testing.T) {
	envoyer, _, _, messages := bancMessage()
	notificateur := &notificateurMessageFaux{erreur: errors.New("notification indisponible")}
	envoyer = envoyer.AvecNotificateur(notificateur)

	message, err := envoyer.Executer(context.Background(), "bob", "t1", "alice", "Bonjour")
	if err != nil {
		t.Fatalf("envoi malgré l'échec de notification : %v", err)
	}
	if message.Identifiant != "msg-1" || len(messages.enregistres) != 1 || notificateur.appels != 1 {
		t.Fatalf("message = %+v, enregistrés = %+v, notifications = %d",
			message, messages.enregistres, notificateur.appels)
	}
}
