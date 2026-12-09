package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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
		Messages:         application.NouveauEnvoyerMessage(trajets, reservations, messages, nil),
		Conversations: application.NouveauLireConversation(
			trajets, reservations, messages, identites,
		),
	}))
	t.Cleanup(serveur.Close)
	return serveur, db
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
	chemin := serveur.URL + "/rides/" + trajet + "/messages"
	if correspondant != nil {
		chemin += "?with=" + url.QueryEscape(*correspondant)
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
		var messages []map[string]any
		if err := json.Unmarshal(brut, &messages); err != nil {
			t.Fatalf("décodage de la conversation : %v", err)
		}
		return reponse.StatusCode, messages, nil, string(brut)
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
	if statut != http.StatusOK || messages == nil || len(messages) != 0 || strings.TrimSpace(brut) != "[]" {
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

// lirePageFil : GET du fil de bob avec alice, avec pagination ; rend statut, messages, curseur suivant et erreur.
func lirePageFil(
	t *testing.T,
	serveur *httptest.Server,
	trajet, limite, avant string,
) (int, []map[string]any, string, map[string]any) {
	t.Helper()
	chemin := serveur.URL + "/rides/" + trajet + "/messages?with=alice"
	if limite != "" {
		chemin += "&limit=" + url.QueryEscape(limite)
	}
	if avant != "" {
		chemin += "&before=" + url.QueryEscape(avant)
	}
	requete, err := http.NewRequest(http.MethodGet, chemin, nil)
	if err != nil {
		t.Fatalf("requête : %v", err)
	}
	requete.Header.Set(api.EnTeteAutorisation, autorisationDe(t, "bob"))
	reponse, err := http.DefaultClient.Do(requete)
	if err != nil {
		t.Fatalf("appel : %v", err)
	}
	defer reponse.Body.Close()
	brut, err := io.ReadAll(reponse.Body)
	if err != nil {
		t.Fatalf("lecture de la réponse : %v", err)
	}
	if reponse.StatusCode != http.StatusOK {
		var corps map[string]any
		if err := json.Unmarshal(brut, &corps); err != nil {
			t.Fatalf("décodage de l'erreur : %v", err)
		}
		return reponse.StatusCode, nil, "", corps
	}
	var messages []map[string]any
	if err := json.Unmarshal(brut, &messages); err != nil {
		t.Fatalf("décodage de la page : %v", err)
	}
	return reponse.StatusCode, messages, reponse.Header.Get("X-Next-Cursor"), nil
}

func TestLireConversationPagineSansDoublonNiTrou(t *testing.T) {
	serveur, db := bancMessagesAvecDB(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}
	const total = 5
	// m2 et m3 partagent le même horodatage (la seconde est la précision de la base) : c'est
	// l'identifiant qui départage, sans quoi une page pourrait dupliquer ou perdre un message.
	horodatages := map[int]string{1: "2026-12-01T09:01:00Z", 2: "2026-12-01T09:02:00Z", 3: "2026-12-01T09:02:00Z", 4: "2026-12-01T09:04:00Z", 5: "2026-12-01T09:05:00Z"}
	for i := 1; i <= total; i++ {
		if _, err := db.Exec(`INSERT INTO messages (id, ride_id, sender, recipient, content, created_at)
VALUES (?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("m%d", i), trajet, "bob", "alice", fmt.Sprintf("message %d", i),
			horodatages[i]); err != nil {
			t.Fatalf("création du message %d : %v", i, err)
		}
	}

	// limit=2 sur 5 messages : les deux plus récents, puis les deux précédents (m3 avant m2 à
	// horodatage égal), puis le plus ancien.
	attendues := [][]string{{"m4", "m5"}, {"m2", "m3"}, {"m1"}}
	avant := ""
	for numero, attendue := range attendues {
		statut, messages, suivant, erreur := lirePageFil(t, serveur, trajet, "2", avant)
		if statut != http.StatusOK {
			t.Fatalf("page %d : statut = %d, erreur = %v", numero+1, statut, erreur)
		}
		if len(messages) != len(attendue) {
			t.Fatalf("page %d : %d messages, attendu %d", numero+1, len(messages), len(attendue))
		}
		for i, message := range messages {
			if message["id"] != attendue[i] {
				t.Fatalf("page %d : ids = %v, attendu %v", numero+1, idsDe(messages), attendue)
			}
		}
		derniere := numero == len(attendues)-1
		if derniere && suivant != "" {
			t.Fatalf("dernière page : curseur suivant = %q, attendu absent", suivant)
		}
		if !derniere && suivant == "" {
			t.Fatalf("page %d : curseur suivant absent alors qu'il reste des messages", numero+1)
		}
		avant = suivant
	}
}

func idsDe(messages []map[string]any) []string {
	ids := make([]string, 0, len(messages))
	for _, message := range messages {
		identifiant, _ := message["id"].(string)
		ids = append(ids, identifiant)
	}
	return ids
}

func TestLireConversationRefuseUnePaginationInvalide(t *testing.T) {
	serveur := bancMessages(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}

	cas := []struct {
		nom    string
		limite string
		avant  string
	}{
		{"limite nulle", "0", ""},
		{"limite trop grande", fmt.Sprint(domain.LimiteFilMax + 1), ""},
		{"limite non numérique", "abc", ""},
		{"curseur invalide", "2", "pas-un-curseur"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			statut, _, _, corps := lirePageFil(t, serveur, trajet, c.limite, c.avant)
			if statut != http.StatusBadRequest {
				t.Fatalf("statut = %d, attendu 400 (corps %v)", statut, corps)
			}
		})
	}
}
