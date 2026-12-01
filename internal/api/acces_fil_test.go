package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// Les tests de ce fichier couvrent les accès croisés de CH3 (KAN-11) : aucun message d'un fil
// ne doit être révélé à un utilisateur qui n'en fait pas partie.

func TestAccesFilDeuxPassagersNeSeVoientPas(t *testing.T) {
	serveur := bancMessages(t)
	trajet := publierTrajetChat(t, serveur)
	for _, passager := range []string{"bob", "carol"} {
		if statut, corps := postReservation(t, serveur, trajet, passager); statut != http.StatusCreated {
			t.Fatalf("réservation de %s : statut = %d, corps = %v", passager, statut, corps)
		}
	}
	for _, cas := range []struct{ expediteur, contenu string }{
		{"bob", "secret de bob"},
		{"carol", "secret de carol"},
	} {
		corps := `{"recipient":"alice","content":"` + cas.contenu + `"}`
		if statut, reponse := posterMessage(t, serveur, trajet, cas.expediteur, corps); statut != http.StatusCreated {
			t.Fatalf("message de %s : statut = %d, corps = %v", cas.expediteur, statut, reponse)
		}
	}

	alice, bob, carol := stringPointeur("alice"), stringPointeur("bob"), stringPointeur("carol")

	// Un passager qui ouvre le fil de l'autre reçoit 403 et aucun message n'est révélé.
	for _, cas := range []struct {
		acteur, interdit string
		correspondant    *string
	}{
		{"bob", "secret de carol", carol},
		{"carol", "secret de bob", bob},
	} {
		statut, _, _, brut := lireConversationHTTP(t, serveur, trajet, cas.acteur, cas.correspondant)
		if statut != http.StatusForbidden {
			t.Fatalf("%s lit le fil de l'autre : statut = %d, attendu 403 (corps %s)", cas.acteur, statut, brut)
		}
		if strings.Contains(brut, cas.interdit) {
			t.Errorf("le fil refusé révèle %q : %s", cas.interdit, brut)
		}
	}

	// Chaque partie ne voit que son propre fil, y compris le conducteur.
	for _, cas := range []struct {
		acteur        string
		correspondant *string
		attendu       string
		interdit      string
	}{
		{"bob", alice, "secret de bob", "secret de carol"},
		{"carol", alice, "secret de carol", "secret de bob"},
		{"alice", bob, "secret de bob", "secret de carol"},
		{"alice", carol, "secret de carol", "secret de bob"},
	} {
		statut, messages, corps, brut := lireConversationHTTP(t, serveur, trajet, cas.acteur, cas.correspondant)
		if statut != http.StatusOK {
			t.Fatalf("%s lit %v : statut = %d, erreur = %v", cas.acteur, *cas.correspondant, statut, corps)
		}
		if len(messages) != 1 || messages[0]["content"] != cas.attendu {
			t.Fatalf("%s lit %v : messages = %v, attendu %q", cas.acteur, *cas.correspondant, messages, cas.attendu)
		}
		if strings.Contains(brut, cas.interdit) {
			t.Errorf("fil de %v contient %q : %s", *cas.correspondant, cas.interdit, brut)
		}
	}
}

func TestAccesFilTiersEcritureEtLectureRefusees(t *testing.T) {
	serveur := bancMessages(t)
	trajet := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajet, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}

	// carol a bien un compte, mais n'est ni conductrice ni passagère de ce trajet.
	for _, destinataire := range []string{"alice", "bob"} {
		corps := `{"recipient":"` + destinataire + `","content":"Bonjour"}`
		statut, reponse := posterMessage(t, serveur, trajet, "carol", corps)
		if statut != http.StatusForbidden {
			t.Errorf("carol écrit à %s : statut = %d, attendu 403 (corps %v)", destinataire, statut, reponse)
		}
	}
	alice, bob := stringPointeur("alice"), stringPointeur("bob")
	for _, cas := range []struct {
		acteur        string
		correspondant *string
	}{
		{"carol", alice},
		{"carol", bob},
		{"alice", stringPointeur("carol")},
		{"bob", stringPointeur("carol")},
	} {
		statut, _, corps, _ := lireConversationHTTP(t, serveur, trajet, cas.acteur, cas.correspondant)
		if statut != http.StatusForbidden {
			t.Errorf("%s lit %v : statut = %d, attendu 403 (corps %v)", cas.acteur, *cas.correspondant, statut, corps)
		}
	}

	// L'auto-message reste un 400, distinct du 403 d'un tiers.
	statut, corps := posterMessage(t, serveur, trajet, "bob", `{"recipient":"bob","content":"Bonjour"}`)
	if statut != http.StatusBadRequest {
		t.Errorf("auto-message : statut = %d, attendu 400 (corps %v)", statut, corps)
	}
}

func TestAccesFilTrajetInconnuEtAutreTrajet(t *testing.T) {
	serveur := bancMessages(t)
	trajetA := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajetA, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob : statut = %d, corps = %v", statut, corps)
	}
	if statut, corps := posterMessage(t, serveur, trajetA, "bob",
		`{"recipient":"alice","content":"message du trajet A"}`); statut != http.StatusCreated {
		t.Fatalf("message sur A : statut = %d, corps = %v", statut, corps)
	}

	// Un identifiant de trajet qui n'existe pas est un 404, en lecture comme en écriture.
	if statut, corps := posterMessage(t, serveur, "inconnu", "bob",
		`{"recipient":"alice","content":"Bonjour"}`); statut != http.StatusNotFound {
		t.Errorf("écriture sur trajet inconnu : statut = %d, attendu 404 (corps %v)", statut, corps)
	}
	alice := stringPointeur("alice")
	if statut, _, corps, _ := lireConversationHTTP(t, serveur, "inconnu", "bob", alice); statut != http.StatusNotFound {
		t.Errorf("lecture sur trajet inconnu : statut = %d, attendu 404 (corps %v)", statut, corps)
	}

	// Le fil du trajet A n'apparaît pas quand le même participant ouvre le trajet B.
	trajetB := publierTrajetChat(t, serveur)
	if statut, corps := postReservation(t, serveur, trajetB, "bob"); statut != http.StatusCreated {
		t.Fatalf("réservation de bob sur B : statut = %d, corps = %v", statut, corps)
	}
	statut, messages, corps, brut := lireConversationHTTP(t, serveur, trajetB, "bob", alice)
	if statut != http.StatusOK {
		t.Fatalf("lecture sur B : statut = %d, erreur = %v", statut, corps)
	}
	if len(messages) != 0 || strings.Contains(brut, "message du trajet A") {
		t.Errorf("le fil de A fuit sur B : messages = %v, corps = %s", messages, brut)
	}
}
