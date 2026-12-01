# Wasalni — TP1 Processus unifié et approches agiles

**Énoncé :** cadrage du système « Covoiturage » (voir `enonce.pdf`).
**Système choisi :** plateforme de covoiturage interurbain (API web).
**Nombre de UC :** 12, dont un à risque technique (réservation concurrente : UC3).
**Stack :** Go + SQLite (bibliothèque standard et `modernc.org/sqlite`, sans cgo).
**État actuel :** UC8 (profil), UC1 (publier), UC2 (rechercher), UC7 (détails), UC3 (réserver), UC5 (annuler), UC6
(évaluer), UC9 (modifier/supprimer), UC10 (mes trajets et réservations), UC11 (terminer un trajet) et UC13 (s'authentifier)
sont livrés ; UC12 livre ses notifications par `POST` JSON vers `WASALNI_NOTIFICATION_URL`, avec le journal en repli.
UC3 consomme une place par un décrément conditionnel dans la même transaction que l'écriture, sans surréservation possible
(ADR 0004) ; `bookings.ride_id` référence `rides(id)`. UC6 enregistre une note par couple sur un trajet terminé et alimente
`driver.rating` dans UC7 (ADR 0010) ; UC11 fournit maintenant la transition vers `COMPLETED`. UC13 remplace l'en-tête de
confiance qui existait avant par une session : mots de passe hachés en PBKDF2-HMAC-SHA256 avec un sel aléatoire par compte, jeton
opaque rendu une seule fois et conservé haché, `Authorization: Bearer` exigé sur toutes les routes sauf `/health` et
`/auth/*` (ADR 0011). La photo de profil est
réencodée en **WebP sans perte** de 512 px et 512 Kio au plus, au-delà d'un budget de
pixels qui refuse les bombes de décompression (ADR 0008).

Les tests se lancent avec `go test -race ./...` (la CI fait de même, après `go vet` et un contrôle `gofmt`).

### Configuration

Le binaire se configure par trois variables d'environnement, les deux premières doublées d'un drapeau (le drapeau gagne) :

| Variable | Drapeau | Défaut | Rôle |
|---|---|---|---|
| `WASALNI_ADDR` | `-addr` | `:8080` | adresse d'écoute HTTP |
| `WASALNI_DB` | `-db` | `wasalni.db` | chemin du fichier SQLite (créé et migré au démarrage) |
| `WASALNI_NOTIFICATION_URL` | — | vide | destinataire des événements UC12 ; vide = journal seulement (ADR 0013) |

Aucun service externe n'est requis : la base est un fichier unique, les photos vivent dedans, et les mots de passe sont
hachés par la bibliothèque standard. Le binaire se compile sans cgo : `CGO_ENABLED=0 go build ./cmd/wasalni`.

```bash
CGO_ENABLED=0 go build -o wasalni ./cmd/wasalni        # produit ./wasalni
WASALNI_DB=/tmp/wasalni.db WASALNI_ADDR=127.0.0.1:8080 ./wasalni

curl -s 127.0.0.1:8080/health                          # {"statut":"ok"} : la base est ouverte et le schéma appliqué
```

Une base ordinaire se crée toute seule : `sqlite3 wasalni.db '.tables'` doit lister `bookings`, `credentials`, `ratings`,
`rides`, `sessions` et `users`.

Les notifications partent en `POST` JSON vers `WASALNI_NOTIFICATION_URL` quand elle est définie, sinon elles restent dans
le journal du service. N'importe quel récepteur convient (`ntfy`, `Gotify`, un relais vers Slack, un serveur maison) :

```bash
WASALNI_NOTIFICATION_URL=http://127.0.0.1:9000/hook ./wasalni
# réserve une place : POST /hook {"event":"reservation_accepted","reservation":"…","ride":"…","passenger":"…"}
```

```bash
go run ./cmd/wasalni                                   # écoute sur :8080, base wasalni.db

# 1. s'inscrire : le jeton n'est rendu qu'ici, une seule fois
curl -s -X POST -d '{"id":"amine","password":"motdepasse"}' localhost:8080/auth/register
#    -> 201 {"id":"amine","token":"<jeton>"}  (refusé en 409 si l'identifiant est déjà pris)

# 2. se connecter : même réponse, un nouveau jeton (401 si identifiant ou mot de passe faux)
JETON=$(curl -s -X POST -d '{"id":"amine","password":"motdepasse"}' \
        localhost:8080/auth/login | sed -E 's/.*"token":"([^"]+)".*/\1/')

# 3. appeler une route protégée (toutes le sont, sauf /health et /auth/*)
curl -s -H "Authorization: Bearer $JETON" localhost:8080/profile
curl -s -H "Authorization: Bearer $JETON" localhost:8080/rides            # page de 50 trajets au plus
curl -s -H "Authorization: Bearer $JETON" 'localhost:8080/rides?limit=2'  # puis la page suivante :
curl -s -H "Authorization: Bearer $JETON" 'localhost:8080/rides?limit=2&after=<next_cursor>'
curl -s -H "Authorization: Bearer $JETON" localhost:8080/me/rides      # mes trajets (UC10)
curl -s -H "Authorization: Bearer $JETON" localhost:8080/me/bookings   # mes réservations (UC10)

# 4. fermer la session : le jeton devient inutilisable
curl -s -o /dev/null -w '%{http_code}\n' -X DELETE -H "Authorization: Bearer $JETON" localhost:8080/auth/session
```

Documents de référence : [docs/vision.md](docs/vision.md) (vision, acteurs, UC, priorisation, plan),
[docs/use-case-elaboration.md](docs/use-case-elaboration.md) (fiches détaillées, diagramme de cas d'utilisation) et
[docs/architecture.md](docs/architecture.md) (architecture du service Go, ADR, modèle de données),
[docs/uc3-book-seat.md](docs/uc3-book-seat.md), [docs/uc6-rate-participants.md](docs/uc6-rate-participants.md) et
[docs/uc11-complete-ride.md](docs/uc11-complete-ride.md).

---

## 1. Vision (5 lignes) et acteurs

- **Problème :** les conducteurs roulent avec des places vides alors que les passagers peinent à trouver un transport interurbain fiable et abordable.
- **Utilisateurs :** conducteurs et passagers — deux rôles qu'un utilisateur identifié peut occuper sur différents trajets.
- **Valeur :** publier ou trouver un trajet en quelques clics et retenir une place.
- **Périmètre :** API web simple, une seule plateforme, trajets interurbains uniquement, identité prouvée par une session délivrée par le service (`Authorization: Bearer`), après inscription ou connexion. L'interface utilisateur est entièrement en français.
- **Succès :** aucun trajet surréservé ; chaque réservation est soit active, soit libérée avant l'échéance définie par le conducteur.

### Acteurs

| Acteur | Type | Rôle |
|---|---|---|
| Utilisateur | abstrait (généralisation) | rôle commun : profil, évaluations et historique des trajets |
| Conducteur | principal (`Utilisateur`) | publie, modifie, supprime et termine des trajets |
| Passager | principal (`Utilisateur`) | recherche, réserve, annule une réservation, évalue |
| Système d'authentification | secondaire (intégré depuis UC13) | délivre les sessions ; le service porte lui-même les comptes (ADR 0011) |
| Système de notification | secondaire (externe) | informe les deux parties des changements de statut |

---

## 2. Liste des UC

| ID | Cas d'utilisation | Remarque |
|---|---|---|
| UC1 | Publier un trajet | inclut le délai d'annulation X |
| UC2 | Rechercher des trajets | |
| UC3 | Réserver une place | **risque technique 1** : course sur la dernière place |
| UC5 | Annuler une réservation | libère la place ; échéance = départ - X |
| UC6 | S'évaluer mutuellement | conducteur et passager s'évaluent après la fin du trajet |
| UC7 | Consulter les détails d'un trajet | trajet + profil du conducteur + évaluation avant réservation |
| UC8 | Gérer son profil | créer et modifier nom, âge, sexe, photo |
| UC9 | Modifier ou supprimer un trajet publié | propriétaire uniquement ; la suppression annule les réservations |
| UC10 | Voir mes trajets / réservations | point d'entrée pour annuler et évaluer |
| UC11 | Terminer un trajet | le conducteur marque le trajet terminé ; débloque UC6 |
| UC12 | Recevoir des notifications | système de notification externe ; livraison au mieux |
| UC13 | S'authentifier | inscription, connexion, déconnexion ; jeton `Authorization: Bearer` (ADR 0011) |

La réservation (UC3) et l'annulation (UC5) sont deux UC distincts : UC3 retient la place, UC5 la libère.

---

## 3. Priorisation

Trois critères (énoncé) : valeur métier, risque, impact sur l'architecture. Échelle : 1 = faible, 3 = fort.
Niveau : **haute** (7-9), **moyenne** (5-6), **faible** (3-4).

| UC | Valeur métier | Risque | Impact architecture | Total | Niveau | Ordre |
|---|---|---|---|---|---|---|
| UC3 Réserver une place | 3 | 3 | 3 | **9** | haute | 1 |
| UC1 Publier un trajet | 3 | 1 | 3 | **7** | haute | 2 |
| UC2 Rechercher des trajets | 3 | 1 | 2 | 6 | moyenne | 3 |
| UC13 S'authentifier | 2 | 2 | 2 | 6 | moyenne | 4 |
| UC8 Gérer son profil | 2 | 1 | 2 | 5 | moyenne | 5 |
| UC5 Annuler une réservation | 2 | 2 | 1 | 5 | moyenne | 6 |
| UC9 Modifier ou supprimer un trajet | 2 | 2 | 1 | 5 | moyenne | 7 |
| UC7 Consulter les détails d'un trajet | 2 | 1 | 1 | 4 | faible | 8 |
| UC10 Voir mes trajets / réservations | 2 | 1 | 1 | 4 | faible | 9 |
| UC11 Terminer un trajet | 1 | 2 | 1 | 4 | faible | 10 |
| UC12 Recevoir des notifications | 2 | 1 | 1 | 4 | faible | 11 |
| UC6 S'évaluer mutuellement | 1 | 1 | 1 | 3 | faible | 12 |

### UC à traiter en premier

- **UC3** : il porte le risque de concurrence et impose la structure du cœur du système (trajets, places, réservations).
- **UC1 et UC2** viennent ensuite : ils sont simples, mais nécessaires pour disposer de trajets à réserver.
- Les notifications (UC12) sont déléguées à un système externe ; l'authentification (UC13) est portée par le service depuis UC13 (ADR 0011).

---

## 4. Planification : 3 itérations et 4 phases

La phase **Inception** (points 1 à 4) a lieu avant l'itération 1.

| Itération | Contenu | Phase | Jalon (UP) | Milestone GitHub | Tag Git |
|---|---|---|---|---|---|
| 0 | Vision, UC, dépôt, diagramme de cas d'utilisation | Inception | LCO | Inception | `v0.0-inception` |
| 1 | Architecture de base, UC3 de bout en bout, premier test en CI | Élaboration | LCA | Elaboration | `v0.1-elaboration` |
| 2 | UC13, UC1, UC2, UC7, UC8 | Construction | IOC | Construction | `v0.2-construction` |
| 3 | UC5, UC9, UC10, UC11, UC12, UC6, corrections, revue croisée, livraison | Transition | PR | Transition | `v1.0-transition` |

### Critères de sortie des jalons

| Jalon | Critère |
|---|---|
| LCO | vision et UC validés, dépôt et tickets créés |
| LCA | une route de bout en bout (contrôleur, service, accès aux données) tourne pour UC3, avec un test vert en CI |
| IOC | les UC de l'itération 2 fonctionnent, avec leurs tests |
| PR | tous les UC prévus sont livrés, la revue croisée est faite, la CI est verte |

### Correspondance milestones GitHub, branches et tags

| Milestone | UC (tickets) | Branches | Tag |
|---|---|---|---|
| Inception | cadrage | `main` | `v0.0-inception` |
| Elaboration | UC3 (route de base) + architecture | `architecture-elaboration` | `v0.1-elaboration` |
| Construction | UC13, UC1, UC2, UC7, UC8 | `uc13-authenticate`, `uc1-post-ride`, `uc2-search-rides`, `uc7-ride-details`, `uc8-manage-profile` | `v0.2-construction` |
| Transition | UC5, UC9, UC10, UC11, UC12, UC6 | `uc5-cancel-booking`, `uc9-edit-ride`, `uc10-my-rides`, `uc11-complete-ride`, `uc12-notifications`, `uc6-rate-each-other` | `v1.0-transition` |

---

## 5. Automatisation

`scripts/elaboration.sh` rejoue les étapes 1 à 4 de la partie 1 avec `git` et `gh`
(tickets, milestones, tableau de bord, branche `architecture-elaboration`, CI, tag `v0.1-elaboration`).
`docs/elaboration-manual.md` donne les mêmes étapes à la main.

Le contrôle local est `go vet ./...` puis `go test -race ./...`, plus un contrôle `gofmt` ; ce sont les commandes que la CI exécute (build → vet → format → tests).

a7la nes gafsa

---

## 6. Fonctionnalités planifiées

Les deux fonctionnalités ci-dessous sont **planifiées**, pas encore livrées. Le détail des stories, des critères
d'acceptation et des sprints est dans [docs/backlog-features.md](docs/backlog-features.md). Le suivi opérationnel est
dans Jira, projet **`KAN`**.

UC14 s'ajoute aux 12 UC de la vision initiale ; il est planifié et n'est pas compté dans l'état livré ci-dessus. Cette
feuille de route est un cycle ultérieur : elle ne remplace pas les trois itérations du projet initial (§4).

### 6.1 Chat avec le conducteur (UC14 — prévu)

**Objectif :** permettre au conducteur et à un passager d'échanger des messages texte à propos d'un trajet, avant ou
après la réservation, sans exposer la conversation à un tiers.

**Acteurs :** Conducteur (principal), Passager (secondaire), Système de notification (UC12, optionnel en Sprint 2).

**Règles principales :**

- un fil est identifié par `(trajet, conducteur, passager)` ; le conducteur discute séparément avec chaque passager ;
- un passager ne voit jamais le fil d'un autre passager ;
- seules les deux parties du fil lisent et écrivent ; un tiers reçoit `403` ;
- un passager peut contacter le conducteur avant ou après la réservation ;
- message texte non vide, 1 000 caractères au plus, ordre chronologique ;
- aucune pièce jointe, aucun accusé de lecture, aucun fil de groupe ;
- l'identité vient de la session `Authorization: Bearer` (ADR 0011) ;
- la notification du destinataire est prévue en Sprint 2 (UC12, au mieux).

**Endpoints prévus :**

| Méthode | Route | Statut |
|---|---|---|
| `POST` | `/rides/{id}/messages` | **prévu** |
| `GET` | `/rides/{id}/messages?with=<utilisateur>` | **prévu** |

La pagination (`limit`, `before`) est prévue en Sprint 2 (`KAN-9`).

### 6.2 Avis — extension de UC6 (prévu)

**Objectif :** rendre les avis déjà déposés lisibles sur le profil et sur le trajet, sans dupliquer UC6.

**Acteurs :** Utilisateur (conducteur ou passager), dans les deux rôles.

**Règles principales :**

- l'écriture reste `POST /rides/{id}/ratings`, **déjà livré** par UC6 ; aucun second `POST /reviews` n'est créé ;
- un avis exige un trajet `COMPLETED` (UC11, livré) et une participation au trajet ;
- une évaluation par couple et par trajet ; conducteur et passager s'évaluent, pas d'auto-évaluation ni d'avis entre
  passagers ;
- aucun avis ne peut être modifié ou supprimé après dépôt ;
- la moyenne est calculée à la lecture et arrondie à une décimale (ADR 0010) ;
- la lecture des avis est prévue en Sprint 2, le signalement en Sprint 3.

**Endpoints :**

| Méthode | Route | Statut |
|---|---|---|
| `POST` | `/rides/{id}/ratings` | **livré (UC6)** |
| `GET` | `/rides/{id}/reviews` | **prévu** |
| `GET` | `/users/{id}/reviews` | **prévu** |

## 7. Feuille de route et backlog

La durée d'un sprint est **d'une semaine**. Le board Jira `KAN` est un board simple : il ne gère pas les sprints Jira.
Le découpage est donc porté par les étiquettes `sprint-1`, `sprint-2`, `sprint-3` et par le tableau ci-dessous. Le
projet n'expose pas de champ `Story Points` : l'estimation est dans la description de chaque ticket et dans l'étiquette
`sp-N`.

### Sprint 1 — Chat MVP et vérification UC6

**Objectif :** « Un passager et le conducteur échangent et relisent leurs messages sur un trajet, sans accès d'un
tiers ; UC6 est vérifié. »

| Clé | Story | SP | Statut |
|---|---|---:|---|
| `KAN-6` | CH1 — Envoyer un message | 3 | À faire |
| `KAN-7` | CH2 — Lire la conversation | 2 | À faire |
| `KAN-11` | CH3 — Restreindre l'accès | 3 | À faire |
| `KAN-8` | AV1 — Vérifier UC6 | 3 | Terminé(e) |

**Charge nouvelle : 8 SP** (AV1 est déjà livré). **Démo :** deux comptes, un trajet, un message envoyé, une lecture,
puis une tentative d'accès par un troisième compte qui reçoit `403`.

Le TP traite **uniquement le Sprint 1** : `KAN-6`, `KAN-7`, `KAN-11` et la vérification `KAN-8`. Les autres stories
restent au backlog.

### Sprint 2 — Avis lisibles et chat complété

**Objectif :** « Les avis sont consultables (moyenne, profil, trajet) et le chat devient paginé et notifié. »

`KAN-13` (AV2, 2 SP), `KAN-14` (AV3, 3 SP), `KAN-12` (AV4, 2 SP), `KAN-9` (CH4, 2 SP) et `KAN-10` (CH5, 2 SP) —
**11 SP**.

### Sprint 3 — Modération

**Objectif :** « Un avis inapproprié peut être signalé sans être supprimé. »

`KAN-15` (AV5, 3 SP) — **3 SP**.

### Backlog ordonné

| Ordre | Clé | Story | SP | Priorité | Sprint | Statut |
|---:|---|---|---:|---|---|---|
| 1 | `KAN-6` | CH1 — Envoyer un message | 3 | Haute | 1 | À faire |
| 2 | `KAN-7` | CH2 — Lire la conversation | 2 | Haute | 1 | À faire |
| 3 | `KAN-11` | CH3 — Restreindre l'accès | 3 | Haute | 1 | À faire |
| 4 | `KAN-8` | AV1 — Vérifier UC6 | 3 | Haute | 1 | Terminé(e) |
| 5 | `KAN-13` | AV2 — Note moyenne | 2 | Haute | 2 | À faire |
| 6 | `KAN-14` | AV3 — Avis reçus sur un profil | 3 | Haute | 2 | À faire |
| 7 | `KAN-12` | AV4 — Avis d'un trajet | 2 | Moyenne | 2 | À faire |
| 8 | `KAN-9` | CH4 — Pagination | 2 | Moyenne | 2 | À faire |
| 9 | `KAN-10` | CH5 — Notification | 2 | Basse | 2 | À faire |
| 10 | `KAN-15` | AV5 — Signaler un avis | 3 | Basse | 3 | À faire |

**Total : 25 SP**, dont **22 SP de nouveau travail** (AV1 est déjà livré par UC6).

## 8. Méthode de travail

- **Cadre :** Scrum, sprints d'une semaine, revue de sprint et démo à chaque fin de sprint.
- **Projet Jira :** `KAN` (Wasalni). Les Epics `KAN-5` (chat) et `KAN-4` (avis) portent les stories.
- **Workflow Jira :** `À faire` → `En cours` → `Revue en cours` → `Terminé(e)`. **Aucun passage direct de `À faire` à
  `Terminé(e)`** : l'historique du ticket doit montrer les étapes.
- **Branches :** une branche par incrément, nommée `uc14-<slug>` pour le chat et `uc6-<slug>` pour les avis ; la clé
  Jira figure dans le commit et dans le titre de la PR.
- **Definition of Done :** critères d'acceptation satisfaits, code relu, `go vet ./...`, `gofmt -l .` vide,
  `go test -race ./...` vert en CI, docs à jour, PR mergée avec la clé Jira dans le titre, aucune régression des UC
  voisins (UC6, UC11, UC12, UC13).
- **Rôles du TP :** le backlog complet est dans Jira ; le groupe ne traite que le Sprint 1 pour cette livraison. Les
  affectations seront posées quand les binômes seront confirmés.
