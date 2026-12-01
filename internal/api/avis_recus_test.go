package api_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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
	for _, requete := range []string{"limit=0", "limit=201", "limit=abc", "after=YWJj"} {
		statut, corps := getAvis(t, serveur, "alice", "bob", requete)
		if statut != http.StatusBadRequest {
			t.Errorf("%s : statut = %d, attendu 400 (corps %v)", requete, statut, corps)
		}
	}
}
