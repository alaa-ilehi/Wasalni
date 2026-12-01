package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/api"
	"github.com/alaa-ilehi/wasalni/internal/application"
	"github.com/alaa-ilehi/wasalni/internal/domain"
	"github.com/alaa-ilehi/wasalni/internal/infrastructure/sqlite"
)

// bancMessages : le chat câblé sur une base SQLite réelle, comme dans cmd/wasalni.
func bancMessages(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := sqlite.Ouvrir(context.Background(), filepath.Join(t.TempDir(), "messages.db"))
	if err != nil {
		t.Fatalf("ouverture de la base : %v", err)
	}
	t.Cleanup(func() { db.Close() })

	trajets := sqlite.NouveauTrajetRepository(db)
	reservations := sqlite.NouveauReservationRepository(db)
	messages := sqlite.NouveauMessageRepository(db)
	serveur := httptest.NewServer(api.Routes(api.Deps{
		Authentification: identitePartagee.auth,
		Trajets:          application.NouveauPublierTrajet(trajets, horlogeFigee{}),
		Reservations:     application.NouveauReserverPlace(trajets, reservations, notificateurMuet{}),
		Messages:         application.NouveauEnvoyerMessage(trajets, reservations, messages),
	}))
	t.Cleanup(serveur.Close)
	return serveur
}

func posterMessage(t *testing.T, serveur *httptest.Server, trajet, acteur, corps string) (int, map[string]any) {
	t.Helper()
	requete, err := http.NewRequest(http.MethodPost,
		serveur.URL+"/rides/"+trajet+"/messages", strings.NewReader(corps))
	if err != nil {
		t.Fatalf("requête : %v", err)
	}
	requete.Header.Set("Content-Type", "application/json")
	if acteur != "" {
		requete.Header.Set(api.EnTeteAutorisation, autorisationDe(t, acteur))
	}
	reponse, err := http.DefaultClient.Do(requete)
	if err != nil {
		t.Fatalf("appel : %v", err)
	}
	defer reponse.Body.Close()
	brut, _ := io.ReadAll(reponse.Body)
	charge := map[string]any{}
	if len(brut) > 0 {
		if err := json.Unmarshal(brut, &charge); err != nil {
			t.Fatalf("décodage de la réponse : %v", err)
		}
	}
	return reponse.StatusCode, charge
}

func publierTrajetChat(t *testing.T, serveur *httptest.Server) string {
	t.Helper()
	statut, publie := posterTrajet(t, serveur, "alice", corpsTrajetValide())
	if statut != http.StatusCreated {
		t.Fatalf("publication : statut = %d, corps = %v", statut, publie)
	}
	identifiant, _ := publie["id"].(string)
	return identifiant
}

func TestEnvoyerMessageNominal(t *testing.T) {
	serveur := bancMessages(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}

	statut, message := posterMessage(t, serveur, trajet, "alice", `{"recipient":"bob","content":"Je pars dans 5 minutes."}`)
	if statut != http.StatusCreated {
		t.Fatalf("message du conducteur : statut = %d, corps = %v", statut, message)
	}
	if message["ride_id"] != trajet || message["sender"] != "alice" ||
		message["recipient"] != "bob" || message["content"] != "Je pars dans 5 minutes." {
		t.Errorf("message = %v", message)
	}
	if identifiant, _ := message["id"].(string); identifiant == "" {
		t.Errorf("identifiant absent : %v", message)
	}

	statut, reponse := posterMessage(t, serveur, trajet, "bob", `{"recipient":"alice","content":"  J'arrive.  "}`)
	if statut != http.StatusCreated {
		t.Fatalf("réponse du passager : statut = %d, corps = %v", statut, reponse)
	}
	if reponse["content"] != "J'arrive." {
		t.Errorf("contenu = %q, attendu sans espaces de bord", reponse["content"])
	}
}

func TestEnvoyerMessageRefus(t *testing.T) {
	cas := []struct {
		libelle string
		acteur  string
		corps   string
		trajet  string
		attendu int
	}{
		{"session absente", "", `{"recipient":"alice","content":"Bonjour"}`, "", http.StatusUnauthorized},
		{"corps illisible", "bob", `{"recipient":"alice"`, "", http.StatusBadRequest},
		{"contenu vide", "bob", `{"recipient":"alice","content":"   "}`, "", http.StatusBadRequest},
		{"contenu trop long", "bob",
			`{"recipient":"alice","content":"` + strings.Repeat("x", domain.MessageLongueurMax+1) + `"}`,
			"", http.StatusBadRequest},
		{"auto-message", "bob", `{"recipient":"bob","content":"Bonjour"}`, "", http.StatusBadRequest},
		{"trajet inconnu", "bob", `{"recipient":"alice","content":"Bonjour"}`, "inconnu", http.StatusNotFound},
		{"tiers", "carol", `{"recipient":"bob","content":"Bonjour"}`, "", http.StatusForbidden},
		{"conducteur vers un inconnu", "alice", `{"recipient":"carol","content":"Bonjour"}`, "", http.StatusForbidden},
	}

	for _, c := range cas {
		t.Run(c.libelle, func(t *testing.T) {
			serveur := bancMessages(t)
			trajet := publierTrajetChat(t, serveur)
			if c.trajet != "" {
				trajet = c.trajet
			}
			statut, corps := posterMessage(t, serveur, trajet, c.acteur, c.corps)
			if statut != c.attendu {
				t.Fatalf("statut = %d, attendu %d (corps %v)", statut, c.attendu, corps)
			}
			if message, ok := corps["error"].(string); !ok || message == "" {
				t.Errorf("corps d'erreur = %v", corps)
			}
		})
	}
}
