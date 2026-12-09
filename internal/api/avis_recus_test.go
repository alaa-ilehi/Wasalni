package api_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/api"
)

// getAvis appelle GET /users/{id}/reviews avec la session de l'acteur donnée (vide pour aucune session).
func getAvis(t *testing.T, serveur *httptest.Server, identifiant, acteur, requete string) (int, map[string]any) {
	t.Helper()
	chemin := "/users/" + identifiant + "/reviews"
	if requete != "" {
		chemin += "?" + requete
	}
	appel, err := http.NewRequest(http.MethodGet, serveur.URL+chemin, nil)
	if err != nil {
		t.Fatalf("requête : %v", err)
	}
	if acteur != "" {
		appel.Header.Set(api.EnTeteAutorisation, autorisationDe(t, acteur))
	}
	reponse, err := http.DefaultClient.Do(appel)
	if err != nil {
		t.Fatalf("appel %s : %v", chemin, err)
	}
	defer reponse.Body.Close()
	brut, _ := io.ReadAll(reponse.Body)
	charge := map[string]any{}
	if len(brut) > 0 {
		if err := json.Unmarshal(brut, &charge); err != nil {
			t.Fatalf("réponse non JSON (%d) : %s", reponse.StatusCode, brut)
		}
	}
	return reponse.StatusCode, charge
}

func TestAvisRecusMoyenneEtListeApresTrajetTermine(t *testing.T) {
	serveur, db := bancEvaluations(t)
	if statut, _ := putProfil(t, serveur, "alice", `{"name":"Alice Ben Salah","age":29,"sex":"FEMALE"}`); statut != http.StatusCreated {
		t.Fatalf("profil du conducteur : statut = %d", statut)
	}
	trajet := publierEtTerminer(t, serveur, db, "bob", "carol")
	for _, cas := range []struct{ acteur, corps string }{
		{"bob", `{"score":4,"target":"alice","comment":"ponctuel"}`},
		{"carol", `{"score":5,"target":"alice"}`},
	} {
		if statut, corps := postEvaluation(t, serveur, trajet, cas.acteur, cas.corps); statut != http.StatusCreated {
			t.Fatalf("évaluation de %s : statut = %d, corps = %v", cas.acteur, statut, corps)
		}
	}

	// Un tiers peut consulter les avis reçus : la lecture n'est pas réservée aux participants.
	statut, charge := getAvis(t, serveur, "alice", "dave", "")
	if statut != http.StatusOK {
		t.Fatalf("statut = %d, attendu 200 (corps %v)", statut, charge)
	}
	if moyenne, ok := charge["average"].(float64); !ok || moyenne != 4.5 {
		t.Errorf("average = %v, attendu 4.5", charge["average"])
	}
	if nombre, ok := charge["count"].(float64); !ok || nombre != 2 {
		t.Errorf("count = %v, attendu 2", charge["count"])
	}
	avis, ok := charge["reviews"].([]any)
	if !ok || len(avis) != 2 {
		t.Fatalf("reviews = %v, attendu deux avis", charge["reviews"])
	}
	// Les deux notes sont posées dans la même seconde : l'ordre est alors celui de l'identifiant.
	attendu := map[string]struct {
		note        float64
		commentaire any
	}{
		"bob":   {4, "ponctuel"},
		"carol": {5, nil},
	}
	for _, brut := range avis {
		avisLu := brut.(map[string]any)
		if avisLu["target"] != "alice" {
			t.Errorf("cible inattendue : %v", avisLu["target"])
		}
		evaluateur, _ := avisLu["evaluator"].(string)
		voulu, connu := attendu[evaluateur]
		if !connu {
			t.Errorf("évaluateur inattendu : %v", evaluateur)
			continue
		}
		if avisLu["score"] != voulu.note {
			t.Errorf("%s : score = %v, attendu %v", evaluateur, avisLu["score"], voulu.note)
		}
		if avisLu["comment"] != voulu.commentaire {
			t.Errorf("%s : commentaire = %v, attendu %v", evaluateur, avisLu["comment"], voulu.commentaire)
		}
		delete(attendu, evaluateur)
	}
	if len(attendu) != 0 {
		t.Errorf("avis manquants : %v", attendu)
	}
	if charge["next_cursor"] != nil {
		t.Errorf("next_cursor = %v, attendu null sur la dernière page", charge["next_cursor"])
	}
}

func TestAvisRecusSansAvisDonneMoyenneNulle(t *testing.T) {
	serveur, _ := bancEvaluations(t)
	if statut, _ := putProfil(t, serveur, "alice", `{"name":"Alice Ben Salah","age":29}`); statut != http.StatusCreated {
		t.Fatalf("profil : statut = %d", statut)
	}
	statut, charge := getAvis(t, serveur, "alice", "bob", "")
	if statut != http.StatusOK {
		t.Fatalf("statut = %d, attendu 200", statut)
	}
	if moyenne, present := charge["average"]; !present || moyenne != nil {
		t.Errorf("average = %v (présent : %v), attendu null", moyenne, present)
	}
	if nombre, ok := charge["count"].(float64); !ok || nombre != 0 {
		t.Errorf("count = %v, attendu 0", charge["count"])
	}
	avis, ok := charge["reviews"].([]any)
	if !ok || len(avis) != 0 {
		t.Errorf("reviews = %v, attendu une liste vide", charge["reviews"])
	}
}

func TestAvisRecusInconnuOuSansSession(t *testing.T) {
	serveur, _ := bancEvaluations(t)
	if statut, corps := getAvis(t, serveur, "inconnu", "bob", ""); statut != http.StatusNotFound {
		t.Errorf("utilisateur inconnu : statut = %d, attendu 404 (corps %v)", statut, corps)
	}
	if statut, corps := getAvis(t, serveur, "bob", "", ""); statut != http.StatusUnauthorized {
		t.Errorf("sans session : statut = %d, attendu 401 (corps %v)", statut, corps)
	}
}

func TestAvisRecusPaginationSansDoublonNiPerte(t *testing.T) {
	serveur, db := bancEvaluations(t)
	if statut, _ := putProfil(t, serveur, "alice", `{"name":"Alice Ben Salah","age":29}`); statut != http.StatusCreated {
		t.Fatalf("profil : statut = %d", statut)
	}
	trajet := publierEtTerminer(t, serveur, db, "bob")
	for i, note := range []int{3, 4, 5} {
		_, err := db.Exec(`
INSERT INTO ratings (id, ride_id, evaluator, target, score, comment, created_at)
VALUES (?, ?, ?, 'alice', ?, NULL, ?)`,
			fmt.Sprintf("avis-%d", i), trajet, fmt.Sprintf("eval-%d", i), note,
			fmt.Sprintf("2026-12-0%dT10:00:00Z", i+1))
		if err != nil {
			t.Fatalf("insertion de l'avis %d : %v", i, err)
		}
	}

	statut, premiere := getAvis(t, serveur, "alice", "bob", "limit=2")
	if statut != http.StatusOK {
		t.Fatalf("première page : statut = %d", statut)
	}
	if avis, ok := premiere["reviews"].([]any); !ok || len(avis) != 2 {
		t.Fatalf("première page = %v, attendu deux avis", premiere["reviews"])
	}
	if nombre, ok := premiere["count"].(float64); !ok || nombre != 3 {
		t.Errorf("count = %v, attendu 3 sur toutes les pages", premiere["count"])
	}
	curseur, ok := premiere["next_cursor"].(string)
	if !ok || curseur == "" {
		t.Fatalf("next_cursor = %v, attendu un curseur", premiere["next_cursor"])
	}

	statut, seconde := getAvis(t, serveur, "alice", "bob", "limit=2&after="+curseur)
	if statut != http.StatusOK {
		t.Fatalf("seconde page : statut = %d (corps %v)", statut, seconde)
	}
	avis, ok := seconde["reviews"].([]any)
	if !ok || len(avis) != 1 {
		t.Fatalf("seconde page = %v, attendu un avis", seconde["reviews"])
	}
	if seconde["next_cursor"] != nil {
		t.Errorf("next_cursor = %v, attendu null en fin de page", seconde["next_cursor"])
	}
	vu := map[string]bool{}
	for _, page := range []map[string]any{premiere, seconde} {
		for _, brut := range page["reviews"].([]any) {
			identifiant := brut.(map[string]any)["id"].(string)
			if vu[identifiant] {
				t.Errorf("avis %s présent sur les deux pages", identifiant)
			}
			vu[identifiant] = true
		}
	}
	if len(vu) != 3 {
		t.Errorf("%d avis distincts, attendu 3", len(vu))
	}
}

func TestAvisRecusParametresInvalides(t *testing.T) {
	serveur, _ := bancEvaluations(t)
	if statut, _ := putProfil(t, serveur, "alice", `{"name":"Alice Ben Salah","age":29}`); statut != http.StatusCreated {
		t.Fatalf("profil : statut = %d", statut)
	}
	// YWJj décode en « abc » : base64 valide mais sans séparateur, donc curseur invalide.
	for _, requete := range []string{"limit=0", "limit=201", "limit=-1", "limit=abc", "after=YWJj", "before=YWJj"} {
		statut, corps := getAvis(t, serveur, "alice", "bob", requete)
		if statut != http.StatusBadRequest {
			t.Errorf("%s : statut = %d, attendu 400 (corps %v)", requete, statut, corps)
		}
	}
	if statut, corps := getAvis(t, serveur, "alice", "bob", "limit=200"); statut != http.StatusOK {
		t.Errorf("limit=200 : statut = %d, attendu 200 (corps %v)", statut, corps)
	}
}

// AV3 : plusieurs avis, plusieurs pages, du plus récent au plus ancien, avec note, commentaire,
// trajet, auteur et date sur chaque avis.
func TestAvisRecusDuPlusRecentAuPlusAncienSurPlusieursPages(t *testing.T) {
	serveur, db := bancEvaluations(t)
	if statut, _ := putProfil(t, serveur, "alice", `{"name":"Alice Ben Salah","age":29}`); statut != http.StatusCreated {
		t.Fatalf("profil : statut = %d", statut)
	}
	trajet := publierEtTerminer(t, serveur, db, "bob")
	// Cinq avis à des dates distinctes, insérés dans le désordre : l'ordre rendu ne doit venir que de la date.
	// Les deux derniers partagent la même seconde ; l'identifiant les départage alors.
	avisInseres := []struct {
		id, auteur, date string
		note             int
		commentaire      any
	}{
		{"avis-c", "eval-c", "2026-12-03T10:00:00Z", 3, "correct"},
		{"avis-a", "eval-a", "2026-12-01T10:00:00Z", 1, nil},
		{"avis-e", "eval-e", "2026-12-05T10:00:00Z", 5, "parfait"},
		{"avis-b", "eval-b", "2026-12-02T10:00:00Z", 2, "en retard"},
		{"avis-d", "eval-d", "2026-12-05T10:00:00Z", 4, nil},
	}
	for _, avis := range avisInseres {
		if _, err := db.Exec(`
INSERT INTO ratings (id, ride_id, evaluator, target, score, comment, created_at)
VALUES (?, ?, ?, 'alice', ?, ?, ?)`,
			avis.id, trajet, avis.auteur, avis.note, avis.commentaire, avis.date); err != nil {
			t.Fatalf("insertion de %s : %v", avis.id, err)
		}
	}

	var (
		lus     []map[string]any
		curseur string
		pages   int
	)
	for {
		requete := "limit=2"
		if curseur != "" {
			requete += "&before=" + url.QueryEscape(curseur)
		}
		statut, page := getAvis(t, serveur, "alice", "bob", requete)
		if statut != http.StatusOK {
			t.Fatalf("page %d : statut = %d (corps %v)", pages+1, statut, page)
		}
		pages++
		if nombre, ok := page["count"].(float64); !ok || nombre != 5 {
			t.Errorf("page %d : count = %v, attendu 5", pages, page["count"])
		}
		for _, brut := range page["reviews"].([]any) {
			lus = append(lus, brut.(map[string]any))
		}
		suivant, ok := page["next_cursor"].(string)
		if !ok {
			break
		}
		curseur = suivant
		if pages > 5 {
			t.Fatal("pagination sans fin")
		}
	}

	if pages != 3 {
		t.Errorf("%d pages, attendu 3 (2 + 2 + 1)", pages)
	}
	attendus := []struct {
		id, auteur, date, commentaire string
		note                          float64
	}{
		{"avis-e", "eval-e", "2026-12-05T10:00:00Z", "parfait", 5},
		{"avis-d", "eval-d", "2026-12-05T10:00:00Z", "", 4},
		{"avis-c", "eval-c", "2026-12-03T10:00:00Z", "correct", 3},
		{"avis-b", "eval-b", "2026-12-02T10:00:00Z", "en retard", 2},
		{"avis-a", "eval-a", "2026-12-01T10:00:00Z", "", 1},
	}
	if len(lus) != len(attendus) {
		t.Fatalf("%d avis lus, attendu %d : %v", len(lus), len(attendus), lus)
	}
	for i, voulu := range attendus {
		avis := lus[i]
		if avis["id"] != voulu.id {
			t.Errorf("position %d : id = %v, attendu %s", i, avis["id"], voulu.id)
			continue
		}
		if avis["evaluator"] != voulu.auteur || avis["ride_id"] != trajet || avis["created_at"] != voulu.date ||
			avis["score"] != voulu.note {
			t.Errorf("%s : avis = %v", voulu.id, avis)
		}
		commentaire, _ := avis["comment"].(string)
		if commentaire != voulu.commentaire {
			t.Errorf("%s : commentaire = %q, attendu %q", voulu.id, commentaire, voulu.commentaire)
		}
	}
}
