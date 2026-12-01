package api_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alaa-ilehi/wasalni/internal/api"
)

func getAvisTrajet(t *testing.T, serveur *httptest.Server, trajet, acteur string) (int, map[string]any) {
	t.Helper()
	requete, err := http.NewRequest(http.MethodGet, serveur.URL+"/rides/"+trajet+"/reviews", nil)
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
	var charge map[string]any
	if err := json.NewDecoder(reponse.Body).Decode(&charge); err != nil {
		t.Fatalf("décodage de la réponse : %v", err)
	}
	return reponse.StatusCode, charge
}

func TestListerAvisTrajetPourLesParticipants(t *testing.T) {
	serveur, db := bancEvaluations(t)
	trajet := publierEtTerminer(t, serveur, db, "bob", "carol")
	for _, evaluation := range []struct {
		acteur, corps string
	}{
		{"bob", `{"score":4,"comment":"ponctuel","target":"alice"}`},
		{"alice", `{"score":5,"target":"bob"}`},
	} {
		if statut, corps := postEvaluation(t, serveur, trajet, evaluation.acteur, evaluation.corps); statut != http.StatusCreated {
			t.Fatalf("création de l'avis : statut = %d, corps = %v", statut, corps)
		}
	}
	if _, err := db.Exec(`UPDATE ratings SET created_at = '2026-12-01T11:00:00Z' WHERE ride_id = ? AND evaluator = 'bob'`, trajet); err != nil {
		t.Fatalf("horodatage de l'avis le plus récent : %v", err)
	}
	if _, err := db.Exec(`UPDATE ratings SET created_at = '2026-12-01T10:00:00Z' WHERE ride_id = ? AND evaluator = 'alice'`, trajet); err != nil {
		t.Fatalf("horodatage de l'avis précédent : %v", err)
	}

	for _, participant := range []string{"alice", "bob"} {
		statut, charge := getAvisTrajet(t, serveur, trajet, participant)
		if statut != http.StatusOK {
			t.Fatalf("lecture par %s : statut = %d, corps = %v", participant, statut, charge)
		}
		avis, ok := charge["reviews"].([]any)
		if !ok || len(avis) != 2 {
			t.Fatalf("avis = %#v, attendu une liste de deux éléments", charge["reviews"])
		}
		for _, element := range avis {
			avisJSON, ok := element.(map[string]any)
			if !ok {
				t.Fatalf("avis = %#v, attendu un objet", element)
			}
			for _, champ := range []string{"id", "ride_id", "evaluator", "target", "score", "created_at"} {
				if avisJSON[champ] == nil || avisJSON[champ] == "" {
					t.Errorf("champ %q absent de l'avis %#v", champ, avisJSON)
				}
			}
			if avisJSON["ride_id"] != trajet {
				t.Errorf("ride_id = %v, attendu %q", avisJSON["ride_id"], trajet)
			}
		}
	}

	_, charge := getAvisTrajet(t, serveur, trajet, "bob")
	avis := charge["reviews"].([]any)
	premierAvis := avis[0].(map[string]any)
	if premierAvis["comment"] != "ponctuel" || premierAvis["evaluator"] != "bob" {
		t.Errorf("premier avis = %#v, attendu l'avis le plus récent", premierAvis)
	}
}

func TestListerAvisTrajetErreursHTTP(t *testing.T) {
	for _, cas := range []struct {
		nom      string
		acteur   string
		trajet   string
		preparer func(*testing.T, *httptest.Server, *sql.DB) string
		attendu  int
	}{
		{
			nom: "sans session", attendu: http.StatusUnauthorized,
			preparer: func(t *testing.T, serveur *httptest.Server, db *sql.DB) string {
				return publierEtTerminer(t, serveur, db, "bob")
			},
		},
		{
			nom: "non participant", acteur: "carol", attendu: http.StatusForbidden,
			preparer: func(t *testing.T, serveur *httptest.Server, db *sql.DB) string {
				return publierEtTerminer(t, serveur, db, "bob")
			},
		},
		{
			nom: "trajet inconnu", acteur: "alice", trajet: "inconnu", attendu: http.StatusNotFound,
		},
		{
			nom: "trajet non terminé", acteur: "alice", attendu: http.StatusConflict,
			preparer: func(t *testing.T, serveur *httptest.Server, _ *sql.DB) string {
				statut, charge := posterTrajet(t, serveur, "alice", corpsTrajetValide())
				if statut != http.StatusCreated {
					t.Fatalf("publication : statut = %d, corps = %v", statut, charge)
				}
				return charge["id"].(string)
			},
		},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			serveur, db := bancEvaluations(t)
			trajet := cas.trajet
			if cas.preparer != nil {
				trajet = cas.preparer(t, serveur, db)
			}
			statut, charge := getAvisTrajet(t, serveur, trajet, cas.acteur)
			if statut != cas.attendu {
				t.Fatalf("statut = %d, attendu %d (corps %v)", statut, cas.attendu, charge)
			}
			if charge["error"] == nil {
				t.Errorf("corps d'erreur absent : %v", charge)
			}
		})
	}
}
