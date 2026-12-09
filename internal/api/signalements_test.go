package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/api"
)

// postSignalement appelle POST /reviews/{id}/report avec la session de l'acteur (vide pour aucune session).
func postSignalement(t *testing.T, serveur *httptest.Server, avis, acteur, corps string) (int, map[string]any) {
	t.Helper()
	requete, err := http.NewRequest(http.MethodPost,
		serveur.URL+"/reviews/"+avis+"/report", strings.NewReader(corps))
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
			t.Fatalf("réponse non JSON (%d) : %s", reponse.StatusCode, brut)
		}
	}
	return reponse.StatusCode, charge
}

// avisDeBobSurAlice prépare un trajet terminé et l'avis de bob sur alice ; il rend l'identifiant de l'avis.
func avisDeBobSurAlice(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	serveur, db := bancEvaluations(t)
	if statut, _ := putProfil(t, serveur, "alice", `{"name":"Alice Ben Salah","age":29}`); statut != http.StatusCreated {
		t.Fatalf("profil : statut = %d", statut)
	}
	trajet := publierEtTerminer(t, serveur, db, "bob")
	statut, avis := postEvaluation(t, serveur, trajet, "bob", `{"score":1,"target":"alice","comment":"propos déplacés"}`)
	if statut != http.StatusCreated {
		t.Fatalf("évaluation : statut = %d, corps = %v", statut, avis)
	}
	identifiant, _ := avis["id"].(string)
	if identifiant == "" {
		t.Fatalf("évaluation sans identifiant : %v", avis)
	}
	return serveur, identifiant
}

func TestSignalerUnAvisCreeLeSignalementSansSupprimerLAvis(t *testing.T) {
	serveur, avis := avisDeBobSurAlice(t)

	// Alice, cible de l'avis, le signale ; tout utilisateur connecté le pourrait.
	statut, corps := postSignalement(t, serveur, avis, "alice", `{"reason":"  commentaire insultant  "}`)
	if statut != http.StatusCreated {
		t.Fatalf("statut = %d, attendu 201 (corps %v)", statut, corps)
	}
	if corps["review_id"] != avis || corps["reporter"] != "alice" || corps["reason"] != "commentaire insultant" {
		t.Errorf("signalement = %v", corps)
	}
	if identifiant, _ := corps["id"].(string); identifiant == "" {
		t.Errorf("signalement sans identifiant : %v", corps)
	}
	if date, _ := corps["created_at"].(string); date == "" {
		t.Errorf("signalement sans date : %v", corps)
	}

	// Un autre utilisateur peut signaler le même avis.
	if statut, corps := postSignalement(t, serveur, avis, "dave", `{"reason":"spam"}`); statut != http.StatusCreated {
		t.Errorf("second auteur : statut = %d, attendu 201 (corps %v)", statut, corps)
	}

	// Le signalement ne supprime pas l'avis : il reste lisible sur le profil de la cible.
	statut, recus := getAvis(t, serveur, "alice", "dave", "")
	if statut != http.StatusOK {
		t.Fatalf("lecture des avis : statut = %d", statut)
	}
	liste, _ := recus["reviews"].([]any)
	if len(liste) != 1 || liste[0].(map[string]any)["id"] != avis {
		t.Errorf("avis après signalement = %v, attendu l'avis %s toujours présent", recus["reviews"], avis)
	}
	if nombre, _ := recus["count"].(float64); nombre != 1 {
		t.Errorf("count = %v, attendu 1", recus["count"])
	}
}

func TestSignalerDeuxFoisLeMemeAvisDonne409(t *testing.T) {
	serveur, avis := avisDeBobSurAlice(t)
	if statut, corps := postSignalement(t, serveur, avis, "alice", `{"reason":"insulte"}`); statut != http.StatusCreated {
		t.Fatalf("premier signalement : statut = %d (corps %v)", statut, corps)
	}
	if statut, corps := postSignalement(t, serveur, avis, "alice", `{"reason":"autre motif"}`); statut != http.StatusConflict {
		t.Errorf("doublon : statut = %d, attendu 409 (corps %v)", statut, corps)
	}
}

func TestSignalerUnAvisErreurs(t *testing.T) {
	serveur, avis := avisDeBobSurAlice(t)
	for _, cas := range []struct {
		nom, avis, acteur, corps string
		attendu                  int
	}{
		{"sans session", avis, "", `{"reason":"spam"}`, http.StatusUnauthorized},
		{"avis inconnu", "inconnu", "alice", `{"reason":"spam"}`, http.StatusNotFound},
		{"motif absent", avis, "alice", `{}`, http.StatusBadRequest},
		{"motif vide", avis, "alice", `{"reason":"   "}`, http.StatusBadRequest},
		{"motif trop long", avis, "alice", `{"reason":"` + strings.Repeat("a", 501) + `"}`, http.StatusBadRequest},
		{"champ inconnu", avis, "alice", `{"reason":"spam","extra":1}`, http.StatusBadRequest},
		{"JSON invalide", avis, "alice", `{`, http.StatusBadRequest},
	} {
		if statut, corps := postSignalement(t, serveur, cas.avis, cas.acteur, cas.corps); statut != cas.attendu {
			t.Errorf("%s : statut = %d, attendu %d (corps %v)", cas.nom, statut, cas.attendu, corps)
		}
	}
	// Les refus n'ont rien enregistré : le premier vrai signalement d'alice passe encore.
	if statut, corps := postSignalement(t, serveur, avis, "alice", `{"reason":"spam"}`); statut != http.StatusCreated {
		t.Errorf("signalement après refus : statut = %d, attendu 201 (corps %v)", statut, corps)
	}
}
