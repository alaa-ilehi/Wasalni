package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	serveur, _ := bancMessagesAvecDB(t)
	return serveur
}

func bancMessagesAvecDB(t *testing.T) (*httptest.Server, *sql.DB) {
	return bancMessagesAvecNotificateur(t, nil)
}

func bancMessagesAvecNotificateur(
	t *testing.T,
	notificateur application.NotificateurMessage,
) (*httptest.Server, *sql.DB) {
	t.Helper()
	db, err := sqlite.Ouvrir(context.Background(), filepath.Join(t.TempDir(), "messages.db"))
	if err != nil {
		t.Fatalf("ouverture de la base : %v", err)
	}
	t.Cleanup(func() { db.Close() })

	trajets := sqlite.NouveauTrajetRepository(db)
	reservations := sqlite.NouveauReservationRepository(db)
	messages := sqlite.NouveauMessageRepository(db)
	identites := sqlite.NouveauCredentialRepository(db)
	for _, identifiant := range []string{"alice", "bob", "carol"} {
		if err := identites.Enregistrer(context.Background(), domain.Credential{
			Identifiant: identifiant,
			Sel:         []byte("sel"),
			Condensat:   []byte("hash"),
			Iterations:  1,
		}); err != nil {
			t.Fatalf("création de l'identité %s : %v", identifiant, err)
		}
	}
	serveur := httptest.NewServer(api.Routes(api.Deps{
		Authentification: identitePartagee.auth,
		Trajets:          application.NouveauPublierTrajet(trajets, horlogeFigee{}),
		Reservations:     application.NouveauReserverPlace(trajets, reservations, notificateurMuet{}),
		Messages: application.NouveauEnvoyerMessage(trajets, reservations, messages).
			AvecNotificateur(notificateur),
		Conversations: application.NouveauLireConversation(
			trajets, reservations, messages, identites,
		),
	}))
	t.Cleanup(serveur.Close)
	return serveur, db
}

type notificateurMessageIndisponible struct{}

func (notificateurMessageIndisponible) NotifierMessage(context.Context, domain.Message) error {
	return errors.New("notification indisponible")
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

func lireConversationHTTP(
	t *testing.T,
	serveur *httptest.Server,
	trajet, acteur string,
	correspondant *string,
) (int, []map[string]any, map[string]any, string) {
	t.Helper()
	parametres := url.Values{}
	if correspondant != nil {
		parametres.Set("with", *correspondant)
	}
	return lireConversationAvecParametresHTTP(t, serveur, trajet, acteur, parametres)
}

func lireConversationAvecParametresHTTP(
	t *testing.T,
	serveur *httptest.Server,
	trajet, acteur string,
	parametres url.Values,
) (int, []map[string]any, map[string]any, string) {
	t.Helper()
	chemin := serveur.URL + "/rides/" + trajet + "/messages"
	if chaine := parametres.Encode(); chaine != "" {
		chemin += "?" + chaine
	}
	requete, err := http.NewRequest(http.MethodGet, chemin, nil)
	if err != nil {
		t.Fatalf("requête : %v", err)
	}
	if acteur != "" {
		requete.Header.Set(api.EnTeteAutorisation, autorisationDe(t, acteur))
	}
	reponse, err := http.DefaultClient.Do(requete)
	if err != nil {
		t.Fatalf("appel : %v", err)
	}
	defer reponse.Body.Close()
	brut, err := io.ReadAll(reponse.Body)
	if err != nil {
		t.Fatalf("lecture de la réponse : %v", err)
	}
	if reponse.StatusCode == http.StatusOK {
		var page struct {
			Messages []map[string]any `json:"messages"`
		}
		if err := json.Unmarshal(brut, &page); err != nil {
			t.Fatalf("décodage de la conversation : %v", err)
		}
		return reponse.StatusCode, page.Messages, nil, string(brut)
	}
	var corps map[string]any
	if err := json.Unmarshal(brut, &corps); err != nil {
		t.Fatalf("décodage de l'erreur : %v", err)
	}
	return reponse.StatusCode, nil, corps, string(brut)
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

func TestEnvoyerMessageRepond201SiLaNotificationEchoue(t *testing.T) {
	serveur, db := bancMessagesAvecNotificateur(t, notificateurMessageIndisponible{})
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}

	statut, message := posterMessage(t, serveur, trajet, "alice", `{"recipient":"bob","content":"Bonjour"}`)
	if statut != http.StatusCreated {
		t.Fatalf("message : statut = %d, corps = %v", statut, message)
	}
	identifiant, ok := message["id"].(string)
	if !ok || identifiant == "" {
		t.Fatalf("identifiant du message absent : %v", message)
	}
	var enregistrements int
	if err := db.QueryRow(`SELECT COUNT(*) FROM messages WHERE id = ?`, identifiant).Scan(&enregistrements); err != nil {
		t.Fatalf("lecture du message enregistré : %v", err)
	}
	if enregistrements != 1 {
		t.Fatalf("messages enregistrés = %d, attendu 1", enregistrements)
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

func TestLireConversationPassagerConducteurEtFilVide(t *testing.T) {
	serveur, _ := bancMessagesAvecDB(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}

	statut, message := posterMessage(t, serveur, trajet, "bob", `{"recipient":"alice","content":"Bonjour"}`)
	if statut != http.StatusCreated {
		t.Fatalf("message du passager : statut = %d, corps = %v", statut, message)
	}
	correspondant := "alice"
	statut, messages, corps, _ := lireConversationHTTP(t, serveur, trajet, "bob", &correspondant)
	if statut != http.StatusOK || len(messages) != 1 || messages[0]["sender"] != "bob" {
		t.Fatalf("lecture passager : statut = %d, messages = %v, erreur = %v", statut, messages, corps)
	}

	if statut, corps := postReservation(t, serveur, trajet, "carol"); statut != http.StatusCreated {
		t.Fatalf("réservation de carol : statut = %d, corps = %v", statut, corps)
	}
	correspondant = "carol"
	statut, messages, corps, brut := lireConversationHTTP(t, serveur, trajet, "alice", &correspondant)
	if statut != http.StatusOK || messages == nil || len(messages) != 0 ||
		!strings.Contains(brut, `"messages":[]`) || !strings.Contains(brut, `"next_cursor":null`) {
		t.Fatalf("fil vide : statut = %d, messages = %#v, brut = %q, erreur = %v", statut, messages, brut, corps)
	}
}

func TestLireConversationConducteurVersPassagerReserveEtOrdreChronologique(t *testing.T) {
	serveur, db := bancMessagesAvecDB(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}
	for _, message := range []struct {
		id, sender, recipient, content, created string
	}{
		{"m2", "bob", "alice", "deux", "2026-12-01T10:00:00Z"},
		{"m1", "alice", "bob", "un", "2026-12-01T09:00:00Z"},
	} {
		if _, err := db.Exec(`INSERT INTO messages (id, ride_id, sender, recipient, content, created_at)
VALUES (?, ?, ?, ?, ?, ?)`, message.id, trajet, message.sender, message.recipient,
			message.content, message.created); err != nil {
			t.Fatalf("création du message %s : %v", message.id, err)
		}
	}

	correspondant := "bob"
	statut, messages, corps, _ := lireConversationHTTP(t, serveur, trajet, "alice", &correspondant)
	if statut != http.StatusOK || len(messages) != 2 || messages[0]["id"] != "m1" || messages[1]["id"] != "m2" {
		t.Fatalf("lecture conducteur : statut = %d, messages = %v, erreur = %v", statut, messages, corps)
	}
}

func TestLireConversationPaginationStableSurTroisPages(t *testing.T) {
	serveur, db := bancMessagesAvecDB(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}
	for _, message := range []struct {
		id, sender, recipient, created string
	}{
		{"m1", "bob", "alice", "2026-12-01T09:00:00Z"},
		{"m2", "alice", "bob", "2026-12-01T10:00:00Z"},
		{"m3", "bob", "alice", "2026-12-01T10:00:00Z"},
		{"m4", "alice", "bob", "2026-12-01T11:00:00Z"},
		{"m5", "bob", "alice", "2026-12-01T12:00:00Z"},
	} {
		if _, err := db.Exec(`INSERT INTO messages (id, ride_id, sender, recipient, content, created_at)
VALUES (?, ?, ?, ?, ?, ?)`, message.id, trajet, message.sender, message.recipient, message.id, message.created); err != nil {
			t.Fatalf("création du message %s : %v", message.id, err)
		}
	}

	parametres := url.Values{"with": {"alice"}, "limit": {"2"}}
	statut, page1, corps, brut := lireConversationAvecParametresHTTP(t, serveur, trajet, "bob", parametres)
	if statut != http.StatusOK || len(page1) != 2 || page1[0]["id"] != "m4" || page1[1]["id"] != "m5" {
		t.Fatalf("page 1 : statut = %d, messages = %v, erreur = %v", statut, page1, corps)
	}
	curseur1 := extraireCurseurSuivant(t, brut)
	if curseur1 == "" {
		t.Fatal("page 1 : curseur suivant absent")
	}

	parametres.Set("before", curseur1)
	statut, page2, corps, brut := lireConversationAvecParametresHTTP(t, serveur, trajet, "bob", parametres)
	if statut != http.StatusOK || len(page2) != 2 || page2[0]["id"] != "m2" || page2[1]["id"] != "m3" {
		t.Fatalf("page 2 : statut = %d, messages = %v, erreur = %v", statut, page2, corps)
	}
	curseur2 := extraireCurseurSuivant(t, brut)
	if curseur2 == "" {
		t.Fatal("page 2 : curseur suivant absent")
	}

	parametres.Set("before", curseur2)
	statut, page3, corps, brut := lireConversationAvecParametresHTTP(t, serveur, trajet, "bob", parametres)
	if statut != http.StatusOK || len(page3) != 1 || page3[0]["id"] != "m1" ||
		extraireCurseurSuivant(t, brut) != "" {
		t.Fatalf("page 3 : statut = %d, messages = %v, erreur = %v", statut, page3, corps)
	}
}

func TestLireConversationRefuseUnePaginationInvalide(t *testing.T) {
	serveur := bancMessages(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}
	statut, messages, corps, _ := lireConversationAvecParametresHTTP(
		t, serveur, trajet, "bob", url.Values{"with": {"alice"}, "limit": {"200"}},
	)
	if statut != http.StatusOK || len(messages) != 0 {
		t.Fatalf("limite maximale : statut = %d, messages = %v, erreur = %v", statut, messages, corps)
	}
	for _, parametres := range []url.Values{
		{"with": {"alice"}, "limit": {"0"}},
		{"with": {"alice"}, "limit": {"201"}},
		{"with": {"alice"}, "limit": {"abc"}},
		{"with": {"alice"}, "limit": {""}},
		{"with": {"alice"}, "before": {"not-a-cursor"}},
		{"with": {"alice"}, "before": {""}},
		{"with": {"alice"}, "limit": {"2", "3"}},
	} {
		statut, _, corps, _ := lireConversationAvecParametresHTTP(t, serveur, trajet, "bob", parametres)
		if statut != http.StatusBadRequest {
			t.Errorf("paramètres %v : statut = %d, attendu 400 (corps %v)", parametres, statut, corps)
		}
	}
}

func extraireCurseurSuivant(t *testing.T, brut string) string {
	t.Helper()
	var page struct {
		CurseurSuivant *string `json:"next_cursor"`
	}
	if err := json.Unmarshal([]byte(brut), &page); err != nil {
		t.Fatalf("décodage du curseur : %v", err)
	}
	if page.CurseurSuivant == nil {
		return ""
	}
	return *page.CurseurSuivant
}

func TestLireConversationRefuseLesSaisiesEtLesAccesInvalides(t *testing.T) {
	cas := []struct {
		nom           string
		acteur        string
		trajet        string
		correspondant *string
		attendu       int
	}{
		{"sans session", "", "t1", stringPointeur("alice"), http.StatusUnauthorized},
		{"sans with", "alice", "t1", nil, http.StatusBadRequest},
		{"with vide", "alice", "t1", stringPointeur(""), http.StatusBadRequest},
		{"auto conversation", "alice", "t1", stringPointeur("alice"), http.StatusBadRequest},
		{"trajet inconnu", "alice", "inconnu", stringPointeur("bob"), http.StatusNotFound},
		{"correspondant inconnu", "alice", "t1", stringPointeur("inconnu"), http.StatusNotFound},
		{"tiers", "carol", "t1", stringPointeur("alice"), http.StatusForbidden},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			serveur := bancMessages(t)
			if c.trajet == "t1" {
				c.trajet = publierTrajetChat(t, serveur)
			}
			statut, _, corps, _ := lireConversationHTTP(t, serveur, c.trajet, c.acteur, c.correspondant)
			if statut != c.attendu {
				t.Fatalf("statut = %d, attendu %d (corps %v)", statut, c.attendu, corps)
			}
		})
	}
}

func stringPointeur(valeur string) *string { return &valeur }
