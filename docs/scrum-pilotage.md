# Pilotage Agile SCRUM — Wasalni

Document de gestion et de pilotage du projet **Wasalni** (covoiturage interurbain) selon SCRUM.
Il est cohérent avec le projet Jira **`KAN`** et avec le dépôt Git `Wasalni` : chaque élément cité
(clé de ticket, version, document) existe dans l'un des deux.

- **Projet Jira :** `KAN` (« Wasalni »), board `KAN board` (id 1).
- **Dépôt :** `github.com/alaa-ilehi/wasalni` (module Go `github.com/alaa-ilehi/wasalni`).
- **Technologies :** Go 1.26, SQLite (`modernc.org/sqlite`, sans cgo), bibliothèque standard `net/http`.

---

## 1. Organisation de l'équipe SCRUM

L'équipe est une **équipe SCRUM unique**, pluridisciplinaire, de 6 membres.

| Membre | Rôle | Responsabilités dans le projet |
|---|---|---|
| **scottishpanda** | Product Owner | Porte la vision du produit ; tient et **priorise** le Product Backlog ; rédige les User Stories et leurs critères d'acceptation ; valide les incréments lors de la revue ; arbitre le périmètre (chat, avis, modération). |
| **bouslama akram** | Scrum Master | Facilite les événements ; protège l'équipe des interruptions ; tient le board Jira à jour ; suit le burndown et la vélocité ; lève les blocages (droits Jira, champs manquants) ; rappelle la Definition of Done. |
| **Mohamed Amine Ben Fraj** | Developer | Architecture en couches et ports/adaptateurs ; domaine, services applicatifs, API HTTP ; tests ; documentation et ADR. |
| **MOHAMED ALI AYACHI** | Developer | Écriture des messages du chat (CH1) ; vérification de UC6 (AV1) ; tests d'intégration. |
| **Youssef Eladab** | Developer | Lecture de conversation (CH2) ; pagination (CH4) ; notification du destinataire (CH5) ; avis d'un trajet (AV4). |
| **Alaa Ilehi** | Developer | Dépôt GitHub et intégration continue ; revue croisée ; contribution au code du cœur (UC1–UC13). |

**Principes d'équipe.** Pas de hiérarchie technique : le code est relu par un autre membre avant merge
(revue croisée). Le PO ne code pas la même story que celle qu'il accepte le même jour. Le SM n'est pas
chef d'équipe : il facilite.

---

## 2. Pilotage et préparation du projet avec SCRUM

### 2.1 Product Goal

> **Wasalni** : permettre à des voyageurs de **publier, trouver et réserver** des trajets interurbains en
> covoiturage, dans un climat de **confiance vérifiable** (identité authentifiée, avis après trajet,
> messagerie entre conducteur et passager, notifications).

Le Product Goal est unique et durable : toutes les stories du backlog y contribuent, directement ou par
une extension (chat, avis lisibles, modération).

### 2.2 Besoins et fonctionnalités principales

| Besoin utilisateur | Fonctionnalité | UC | État |
|---|---|---|---|
| Trouver un trajet | Rechercher des trajets (lieu, destination, date) | UC2 | livré |
| Offrir un trajet | Publier un trajet (lieux, heure, places, prix, délai d'annulation X) | UC1 | livré |
| Réserver | Réserver une place (sans surréservation) | UC3 | livré |
| Se rétracter | Annuler une réservation avant `départ − X` | UC5 | livré |
| Se décider | Consulter les détails d'un trajet et le profil du conducteur | UC7 | livré |
| Se présenter | Gérer son profil (nom, sexe, âge, photo) | UC8 | livré |
| Organiser | Modifier ou supprimer son trajet | UC9 | livré |
| Suivre son activité | Voir mes trajets et réservations | UC10 | livré |
| Clôturer | Terminer un trajet (conducteur) | UC11 | livré |
| Se faire confiance | S'évaluer mutuellement après le trajet | UC6 | livré |
| Discuter | Chat conducteur ↔ passager | UC14 | livré |
| Savoir ce qui se passe | Recevoir des notifications | UC12 | livré |
| Accéder au service | S'authentifier | UC13 | livré |

Les UC du cœur (12 cas d'utilisation) constituent le produit principal (`docs/vision.md`). Les extensions **chat** et
**avis lisibles** sont découpées en stories dans Jira (section 3.3).

### 2.3 Product Backlog (ordonné et priorisé)

Le backlog est porté par les étiquettes Jira (`feature`, `chat`, `avis`, `ucN`, `sp-N`, `sprint-N`) et
par les priorités Jira. Les deux Epics d'extension :

| Clé | Epic | Contenu |
|---|---|---|
| `KAN-5` | Chat avec le conducteur (UC14) | CH1 à CH5 |
| `KAN-4` | Avis — extension de UC6 | AV1 à AV5 |

Ordre du backlog (du plus prioritaire au moins prioritaire), avec l'estimation et le sprint prévu :

| Ordre | Clé | Story | SP | Priorité Jira | Sprint |
|---:|---|---|---:|---|---|
| 1 | `KAN-6` | CH1 — Envoyer un message sur un trajet | 3 | High | 1 |
| 2 | `KAN-7` | CH2 — Lire la conversation d'un trajet | 2 | High | 1 |
| 3 | `KAN-11` | CH3 — Restreindre l'accès au conducteur et au passager du fil | 3 | High | 1 |
| 4 | `KAN-8` | AV1 — Noter l'autre partie après la fin du trajet (vérification UC6) | 3 | High | 1 |
| 5 | `KAN-13` | AV2 — Voir la note moyenne d'un conducteur | 2 | High | 2 |
| 6 | `KAN-14` | AV3 — Lister les avis reçus sur un profil | 3 | High | 2 |
| 7 | `KAN-12` | AV4 — Lister les avis d'un trajet | 2 | Medium | 2 |
| 8 | `KAN-9` | CH4 — Paginer l'historique des messages | 2 | Medium | 2 |
| 9 | `KAN-10` | CH5 — Notifier le destinataire d'un nouveau message (UC12) | 2 | Low | 2 |
| 10 | `KAN-15` | AV5 — Signaler un avis inapproprié | 3 | Low | 3 |

**Total : 25 SP**, dont **22 SP de nouveau travail** (AV1 vérifie une fonctionnalité déjà livrée par UC6).

Critères de priorisation : **valeur métier** (sécurité et confiance d'abord), **risque** (l'accès au fil et
la concurrence de réservation sont les plus risqués), **impact sur l'architecture** (un champ ou un port
nouveau plutôt qu'une réécriture).

### 2.4 Architecture du système

Architecture en **quatre couches**, chacune dans un paquet Go (`internal/`), avec **ports et adaptateurs**
(ADR 0001) :

| Couche | Paquet | Rôle |
|---|---|---|
| Domaine | `internal/domain` | Entités (`Trajet`, `Reservation`, `Evaluation`, `Message`…), invariants, interfaces des ports (`ports.go`), erreurs métier. Aucune dépendance à HTTP ni à SQLite. |
| Application | `internal/application` | Un service par cas d'utilisation (`ReserverPlace`, `EnvoyerMessage`, `VoirAvisRecus`…). Orchestre le domaine et les ports. |
| Infrastructure | `internal/infrastructure` | Adaptateurs : persistance SQLite, notifications (webhook HTTP ou journal), photos (WebP). |
| API | `internal/api` | Adaptateur HTTP : routes, décodage, authentification, correspondance unique des erreurs de domaine vers les statuts HTTP. |

Vues disponibles : `docs/uml/architecture-components.puml` (conteneurs), `docs/architecture.md` (contexte,
conteneurs, composants, ports, contrat HTTP, modèle de données), et un diagramme de séquence par UC dans
`docs/uml/` (`uc1`, `uc3`, `uc5`, `uc9`, `uc11`).

Décisions d'architecture consignées en ADR (`docs/adr/`, 13 décisions) : couches et ports (0001),
persistance SQLite sans ORM (0005), erreurs de domaine sans HTTP (0006), concurrence par décrément
atomique (0004), réservation à deux états (0003), authentification par session (0011), notifications au
mieux (0007, 0013), photo WebP (0008), Go (0009), évaluations (0010), suppression logique (0012).

### 2.5 Conception générale

Le flux est toujours le même : **HTTP → service applicatif → port → adaptateur**.

```text
Requête POST /rides/{id}/bookings
        │
        ▼
api.reserverPlace ──► application.ReserverPlace ──► domain (Trajet, Reservation, règles)
                         │                              ▲
                         └──► ports (TrajetRepository, ReservationRepository, Notificateur)
                                    ▲
                              infrastructure/sqlite, infrastructure/notifications
```

Chaque UC a un service applicatif testable sans HTTP ni base réelle (fakes), un adaptateur HTTP testé en
intégration, et un adaptateur SQLite testé sur une base temporaire. Le modèle de classes est dans
`docs/uml/class-model.puml`.

### 2.6 Exigences fonctionnelles et non fonctionnelles

**Fonctionnelles** (résumé) : publier/rechercher/réserver/annuler un trajet, consulter les détails,
gérer son profil, modifier ou supprimer son trajet, lister ses trajets, terminer un trajet, s'évaluer,
échanger des messages, recevoir des notifications, s'authentifier, lire et signaler des avis.

**Non fonctionnelles :**

| Domaine | Exigence | Preuve |
|---|---|---|
| Concurrence | Aucune surréservation, même sous requêtes parallèles | Décrément conditionnel + index unique partiel (ADR 0004), test `test_concurrency` |
| Sécurité | Mots de passe hachés (PBKDF2-HMAC-SHA256, sel aléatoire), jeton opaque rendu une fois et stocké haché, `Authorization: Bearer` exigé sauf `/health` et `/auth/*` | ADR 0011, `internal/api` |
| Autorisation | Un tiers n'accède jamais au fil d'un autre | Règle symétrique lecture/écriture, tests d'accès |
| Déploiement | Un seul binaire, sans cgo, base = un fichier SQLite | `CGO_ENABLED=0 go build` |
| Configuration | `WASALNI_ADDR`, `WASALNI_DB`, `WASALNI_NOTIFICATION_URL` (doublées d'un drapeau) | README §Configuration |
| Fiabilité | Notification au mieux : son échec ne remet jamais en cause l'écriture | ADR 0007, 0013 |
| Performance | Pagination par curseur sur les listes (messages, avis) | `limit`/`before`, plafond 200 |
| Qualité | `go vet`, `gofmt`, `go test -race ./...` verts en CI | `.github/workflows/ci.yml` |
| Maintenabilité | Erreurs de domaine sans HTTP, correspondance unique dans l'adaptateur (ADR 0006) ; décisions en ADR | `docs/adr/` |

---

## 3. Planification et organisation des Sprints

### 3.1 Nombre de Sprints et durée

**3 Sprints de 1 semaine**, du 1er au 21 décembre 2026, suivis d'une revue finale.

| Sprint | Dates | Objectif (Sprint Goal) |
|---|---|---|
| **Sprint 1** | 2026-12-01 → 2026-12-07 | « Un passager et le conducteur échangent et relisent leurs messages sur un trajet, sans accès d'un tiers ; UC6 est vérifié. » |
| **Sprint 2** | 2026-12-08 → 2026-12-14 | « Les avis sont consultables (moyenne, profil, trajet) et le chat devient paginé et notifié. » |
| **Sprint 3** | 2026-12-15 → 2026-12-21 | « Un avis inapproprié peut être signalé sans être supprimé. » |

> Le board `KAN` étant un board simple, Jira ne porte pas ces dates ni ces objectifs : ils sont ici,
> dans `docs/backlog-features.md` et dans les étiquettes `sprint-N`. Les tickets ont tous été livrés les
> 1er et 2 décembre (dates Jira), soit en avance sur le plan.

### 3.2 Décomposition en Epics, User Stories et tâches

```text
Product Goal : covoiturage de confiance
├── Epic KAN-5  Chat avec le conducteur (UC14)
│   ├── Story KAN-6   CH1 Envoyer un message            (3 SP)
│   ├── Story KAN-7   CH2 Lire la conversation          (2 SP)
│   ├── Story KAN-11  CH3 Restreindre l'accès au fil    (3 SP)
│   ├── Story KAN-9   CH4 Paginer l'historique          (2 SP)
│   └── Story KAN-10  CH5 Notifier le destinataire      (2 SP)
├── Epic KAN-4  Avis (extension UC6)
│   ├── Story KAN-8   AV1 Noter après la fin du trajet  (3 SP)
│   ├── Story KAN-13  AV2 Voir la note moyenne          (2 SP)
│   ├── Story KAN-14  AV3 Lister les avis d'un profil   (3 SP)
│   ├── Story KAN-12  AV4 Lister les avis d'un trajet   (2 SP)
│   └── Story KAN-15  AV5 Signaler un avis              (3 SP)
└── Tâches de processus (type Task)
    ├── KAN-16  [Bug] Panique des tests CH2 (corrigé, Done)
    ├── KAN-17  Ajouter le type Bug au schéma KAN (To Do)
    └── KAN-18  Activer board Scrum + Story Points (To Do)
```

Chaque story est découpée en tâches techniques dans la description du ticket : domaine, service
applicatif, adaptateur HTTP, adaptateur SQLite, tests, documentation.

### 3.3 Sprint Backlogs

**Sprint 1** (11 SP, dont 8 SP de nouveau travail) :

| Clé | Story | SP | Assignation | Statut |
|---|---|---:|---|---|
| `KAN-6` | CH1 Envoyer un message | 3 | MOHAMED ALI AYACHI | Done |
| `KAN-7` | CH2 Lire la conversation | 2 | scottishpanda | Done |
| `KAN-11` | CH3 Restreindre l'accès | 3 | Mohamed Amine | Done |
| `KAN-8` | AV1 Vérifier UC6 | 3 | MOHAMED ALI AYACHI | Done |

**Sprint 2** (11 SP) :

| Clé | Story | SP | Assignation | Statut |
|---|---|---:|---|---|
| `KAN-13` | AV2 Note moyenne | 2 | Mohamed Amine | Done |
| `KAN-14` | AV3 Avis reçus sur un profil | 3 | bouslama akram | Done |
| `KAN-12` | AV4 Avis d'un trajet | 2 | Youssef Eladab | Done |
| `KAN-9` | CH4 Pagination | 2 | scottishpanda | Done |
| `KAN-10` | CH5 Notification | 2 | Youssef Eladab | Done |

**Sprint 3** (3 SP) :

| Clé | Story | SP | Assignation | Statut |
|---|---|---:|---|---|
| `KAN-15` | AV5 Signaler un avis | 3 | bouslama akram | Done |

### 3.4 Estimation en Story Points

Échelle de **Fibonacci** (1, 2, 3, 5, 8), estimée en équipe lors du raffinement, en comparant à une story
de référence (CH2 = 2 SP, un lecteur paginé simple). Le champ `Story Points` n'existe pas dans le projet
Jira `KAN` : l'estimation est portée par l'étiquette `sp-N` et par la description de chaque ticket
(`Estimation : N SP`). Voir `KAN-18`.

### 3.5 Critères d'acceptation

Format général : *Étant donné [contexte], quand [action], alors [résultat observable].*

**CH1 / `KAN-6`**
- Étant donné un trajet existant et un expéditeur participant, quand il appelle `POST /rides/{id}/messages`
  avec un contenu non vide, alors l'API répond `201` et enregistre le message avec `ride_id`, expéditeur,
  destinataire et `created_at`.
- Étant donné un contenu vide ou dépassant 1 000 caractères, quand l'appel est fait, alors l'API répond
  `400` sans rien écrire.

**CH2 / `KAN-7`**
- Étant donné un fil existant, quand un participant appelle `GET /rides/{id}/messages?with=<utilisateur>`,
  alors l'API répond `200` avec les messages du plus ancien au plus récent.
- Étant donné un fil vide, quand un participant le lit, alors l'API répond `200` avec une liste vide.
- Étant donné un utilisateur hors du fil, quand il lit, alors l'API répond `403`.

**CH3 / `KAN-11`**
- Étant donné deux passagers du même trajet, quand l'un tente de lire le fil de l'autre, alors `403` et
  aucun message n'est révélé.
- Étant donné un conducteur, quand il ouvre le fil d'un passager, alors il voit uniquement les messages de
  ce fil.
- Étant donné un utilisateur qui n'est ni le conducteur ni le passager, quand il tente d'écrire ou de lire,
  alors `403`.

**CH4 / `KAN-9`** : `?limit=50&before=<curseur>` renvoie au plus `limit` messages sans doublon ni trou ;
`limit` par défaut 50, maximum 200 ; `limit` ou curseur invalide → `400`.

**CH5 / `KAN-10`** : après l'écriture d'un message, un événement `message_received` part vers UC12 ;
l'échec de notification ne remet pas en cause l'écriture (`201` quand même) ; sans URL configurée, le
journal sert de repli (ADR 0013).

**AV1 / `KAN-8`** : `POST /rides/{id}/ratings` accepte une note de 1 à 5 et un commentaire facultatif ; le
trajet doit être `COMPLETED` ; une évaluation par couple et par trajet ; pas d'auto-évaluation ni d'avis
entre passagers.

**AV2 / `KAN-13`** : `GET /users/{id}/reviews` renvoie `average`, `count` et la liste paginée ; moyenne
arrondie à une décimale, `null` et `count = 0` sans avis ; utilisateur inconnu → `404` ; sans session → `401`.

**AV3 / `KAN-14`** : la liste des avis reçus contient note, commentaire, trajet, auteur et date, du plus
récent au plus ancien ; pagination `limit`/`before`, défaut 50, max 200 ; valeurs invalides → `400`.

**AV4 / `KAN-12`** : `GET /rides/{id}/reviews` renvoie les avis du trajet ; trajet non terminé → `409` ;
trajet inconnu → `404` ; non-participant → `403` ; sans session → `401`.

**AV5 / `KAN-15`** : `POST /reviews/{id}/report` avec un motif non vide crée un signalement (`201`) ; un
seul signalement par avis et par utilisateur (`409` au doublon) ; avis inconnu → `404` ; sans session →
`401` ; le signalement ne supprime pas l'avis.

### 3.6 Prototypes et maquettes

Maquettes textuelles des écrans principaux (le produit est une API ; ces écrans représentent le client).

**Recherche de trajets (UC2)**

```text
┌───────────────────────────────────────────────┐
│  D'où  [ Alger        ]  Vers [ Oran        ] │
│  Date  [ 10/12/2026   ]            [ Chercher ] │
├───────────────────────────────────────────────┤
│  Alger ───────────────► Oran                  │
│  10/12 08:30 · 3 places · 1 200 DA             │
│  Youssef ★ 4,5 (12 avis)      [ Voir ] [Réserver]│
└───────────────────────────────────────────────┘
```

**Détails d'un trajet (UC7)** — les champs exigés pour le conducteur

```text
┌───────────────────────────────────────────────┐
│  Alger → Oran                 10/12/2026 08:30│
│  Départ : Gare routière d'Alger, quai 4        │
│  Arrivée : Oran, Esplanade                     │
├───────────────────────────────────────────────┤
│  [photo]  Youssef Eladab                      │
│           Homme · 22 ans · ★ 4,5 (12 avis)    │
│  3 places · 1 200 DA                          │
│  Annulation gratuite jusqu'à 2 h avant le départ│
│                            [ Réserver une place ]│
└───────────────────────────────────────────────┘
```

**Fil de discussion (UC14)**

```text
┌───────────────────────────────────────────────┐
│  Conversation avec Youssef · trajet Alger→Oran│
├───────────────────────────────────────────────┤
│  Moi    08:12  Bonjour, le départ se fait où ? │
│  Youssef 08:15  Gare routière d'Alger, quai 4.  │
│  Moi    08:16  Merci, à demain !                │
├───────────────────────────────────────────────┤
│  [ écrire un message…                    ] [➤] │
└───────────────────────────────────────────────┘
```

**Prototype d'API (UC3)** :

```http
POST /rides/42/bookings
Authorization: Bearer <jeton>
→ 201 {"id": 7, "ride_id": 42, "statut": "ACTIVE", "places_restantes": 2}
→ 409 {"erreur": "plus de place"}   (ou réservation déjà active)
```

### 3.7 Definition of Done (DoD)

Une story est terminée lorsque :

1. tous ses critères d'acceptation sont satisfaits ;
2. le code est relu par un autre membre du groupe ;
3. `go vet ./...` passe ;
4. `gofmt -l .` ne renvoie rien ;
5. `go test -race ./...` passe en CI ;
6. les tests couvrent le domaine, l'application, l'infrastructure et HTTP selon la story ;
7. la documentation est à jour (README, architecture ou ADR si une décision est prise) ;
8. la PR est mergée avec la clé Jira dans le titre, sans push direct sur `main` ;
9. aucun ticket voisin ne régresse (UC6, UC11, UC12 et UC13 restent verts).

### 3.8 Événements SCRUM et leur déroulement

| Événement | Quand | Durée | Déroulement concret |
|---|---|---|---|
| Raffinement | avant chaque sprint | 30 min | Le PO présente les stories en tête de backlog, l'équipe estime en SP et lève les ambiguïtés. |
| Sprint Planning | lundi | 1 h | Le PO rappelle le Sprint Goal ; l'équipe choisit les stories du Sprint Backlog et les découpe en tâches. |
| Daily Scrum | chaque jour | 15 min | Hier / aujourd'hui / blocages ; le board est mis à jour (To Do → In Progress). |
| Développement | pendant le sprint | — | Une branche par story, une PR, revue croisée, CI verte avant merge. |
| Sprint Review | vendredi | 1 h | Démo en direct (API + cliente) devant le PO, qui accepte ou refuse les incréments ; le backlog est réordonné. |
| Rétrospective | vendredi | 45 min | Ce qui a marché / ce qui a coincé / une action concrète pour le sprint suivant. |

---

## 4. Suivi et évaluation de l'avancement

### 4.1 Suivi des User Stories et des tâches

- **Jira** : chaque story a un statut `À faire → En cours → Revue en cours → Terminé(e)` ; aucun passage
  direct de `À faire` à `Terminé(e)`, pour que l'historique montre les étapes.
- **Board** : colonnes To Do / In Progress / In Review / Done.
- **Git** : une branche par story, la clé Jira dans le commit et le titre de la PR, merge après CI verte.
- **Assignation** : chaque story a un responsable (tableaux du §3.3), chaque membre a une story à la fois.

### 4.2 Burndown Chart

Le burndown suit la **charge restante** (SP non terminés) chaque jour, face à la ligne idéale qui va de la
charge du sprint à zéro le dernier jour.

| Sprint | Charge initiale | Charge restante finale | Léger |
|---|---:|---:|---|
| Sprint 1 | 11 SP | 0 SP | 100 % livré (tickets Done le 02/12) |
| Sprint 2 | 11 SP | 0 SP | 100 % livré |
| Sprint 3 | 3 SP | 0 SP | 100 % livré |

Le board `KAN` ne produisant pas le burndown Jira (board simple), cette courbe est reconstituée à partir
des étiquettes `sp-N` et des statuts des tickets ; le mécanisme est le même que celui d'un burndown Jira.

### 4.3 Sprint Reports

| Sprint | Prévu | Réalisé | Écart | Commentaire |
|---|---:|---:|---:|---|
| 1 | 11 SP | 11 SP | 0 | Chat MVP livré + UC6 vérifié ; la story de vérification AV1 ne demande aucun code. |
| 2 | 11 SP | 11 SP | 0 | 5 stories livrées, dont la pagination et la notification. |
| 3 | 3 SP | 3 SP | 0 | Signalement d'avis. |
| **Total** | **25 SP** | **25 SP** | **0** | 3 sprints sur 3 terminés. |

### 4.4 Comparaison prévu / réalisé

```text
SP
12 │  ███       ███
10 │  ███       ███
 8 │  ███       ███
 6 │  ███       ███
 4 │  ███       ███        █
 2 │  ███       ███        █
 0 └──────────────────────────
      Sprint 1  Sprint 2  Sprint 3
```

**Vélocité moyenne : 8,3 SP par sprint** (11, 11, 3). Le Sprint 3 est court en charge car il ne reste que
la modération. Le vrai enseignement : le travail a été livré en deux jours, en avance sur le plan d'une
semaine par sprint — la marge restante servait aux tests, à la revue et aux corrections (par exemple le
bug KAN-16, corrigé dans la PR de CH3).

---

## 5. Manipulation de l'outil JIRA

### 5.1 Configuration du projet

| Élément | État dans `KAN` |
|---|---|
| Projet | `KAN` « Wasalni », type software, board `KAN board` (id 1) |
| Board | board **simple** (`type: simple`) : il **ne gère pas les sprints Jira** |
| Types de tickets | Epic, Story, Task, Subtask — **pas de type Bug** |
| Statuts | To Do / In Progress / In Review / Done (libellés français dans l'interface) |
| Epics | `KAN-4` (avis), `KAN-5` (chat) |
| Stories | `KAN-6` à `KAN-15`, toutes Done |
| Tâches | `KAN-16` (bug, Done), `KAN-17` et `KAN-18` (processus, To Do) |
| Versions (roadmap) | `v0.0-inception`, `v0.1-elaboration`, `v0.2-construction`, `v1.0-transition` |
| Étiquettes | `feature`, `chat`, `avis`, `uc6`, `uc14`, `sp-N`, `sprint-N`, `bug`, `process`, `configuration` |

### 5.2 Ce qui est renseigné et ce qui est adapté

- **Product Backlog** : rempli (2 Epics, 10 stories, 3 tâches), priorisé et ordonné.
- **Estimation** : le champ Story Points n'existe pas → étiquettes `sp-N` et description.
- **Sprints** : le board ne les gère pas → étiquettes `sprint-N`, objectifs et dates dans ce document.
- **Roadmap** : 4 versions de jalon créées, alignées sur les tags Git ; les stories sont rattachées à
  `v0.2-construction` et les tâches de processus à `v1.0-transition`.
- **Assignation** : chaque story est assignée à un membre (voir §3.3).
- **Board Scrum** : colonnes To Do / In Progress / In Review / Done, tenues à jour pendant le sprint.

### 5.3 Blocages et actions

| Ticket | Blocage | Action |
|---|---|---|
| `KAN-17` | Pas de type Bug dans le schéma | Ajouter « Bug » au schéma (admin Jira). En attendant, les anomalies sont des Tasks étiquetées `bug`. |
| `KAN-18` | Pas de board Scrum ni de champ Story Points | Demander un board Scrum et le champ Story Points (admin Jira). En attendant : étiquettes. |

### 5.4 Rapports Jira

`Burndown Chart`, `Velocity Chart` et `Sprint Report` ne sont pas disponibles sur un board simple. Leurs
équivalents manuels sont les tableaux du §4 (charge restante, vélocité, prévu/réalisé). Dès que `KAN-18`
sera traité (board Scrum), ces rapports seront calculés automatiquement par Jira à partir des mêmes tickets.

---

## 6. Livrables et traçabilité

| Livrable demandé | Où il se trouve |
|---|---|
| Organisation de l'équipe SCRUM | ce document, §1 |
| Product Goal et Product Backlog | §2.1–2.3 ; Jira `KAN` |
| Architecture et conception générale | §2.4–2.5 ; `docs/architecture.md`, `docs/uml/` |
| Planification des Sprints et Sprint Backlogs | §3.1–3.3 |
| User Stories et critères d'acceptation | §3.5 ; Jira `KAN-6` à `KAN-15` |
| Prototypes et maquettes | §3.6 |
| Événements SCRUM | §3.8 |
| Definition of Done | §3.7 |
| Suivi et évaluation | §4 |
| Projet Jira configuré | `KAN` (voir §5) |

Documents liés : `docs/vision.md` (vision, acteurs, UC, priorisation, plan des phases),
`docs/use-case-elaboration.md` (fiches UC), `docs/architecture.md` (architecture),
`docs/adr/` (13 décisions), `docs/backlog-features.md` (plan détaillé du backlog chat/avis),
`docs/uml/` (diagrammes PlantUML rendus).

---

## 7. Rétrospective de projet

- **A marché** : une architecture en couches testable sans base réelle ; la CI (`vet`, `gofmt`,
  `test -race`) a attrapé des défauts avant merge ; un ticket par story et une revue croisée.
- **A coincé** : les limites du board Jira (sprints, Story Points, type Bug) ; une collision de merge sur
  `routes.go` et `main.go` lors de deux stories parallèles.
- **Actions** : traiter `KAN-17` et `KAN-18` avec l'admin Jira ; rebaser plus tôt avant d'ouvrir la PR ;
  garder la règle d'un seul fil actif par couple (trajet, conducteur, passager).
