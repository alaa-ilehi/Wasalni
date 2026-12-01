# Backlog des fonctionnalités — chat et avis

Ce document planifie deux fonctionnalités qui prolongent le périmètre livré :

1. **Chat avec le conducteur** — nouveau cas d'utilisation **UC14**, encore **prévu** ;
2. **Avis** — extension de **UC6**, dont l'écriture est déjà livrée, encore **prévue** pour la lecture.

Le suivi opérationnel vit dans Jira, projet **`KAN`**. Les clés sont reportées dans le
[README](../README.md#7-feuille-de-route-et-backlog).

## 1. Contexte

- Les UC1, UC2, UC3, UC5, UC6, UC7, UC8, UC9, UC10, UC11, UC12 et UC13 sont livrés.
- **UC11** (`POST /rides/{id}/complete`) est livré : un trajet peut passer à `COMPLETED`, ce qui débloque UC6.
- **UC6** (`POST /rides/{id}/ratings`) est livré : note de 1 à 5, commentaire facultatif, une évaluation par couple et
  par trajet, moyenne calculée à la lecture (ADR 0010).
- **UC13** est livré : l'identité vient d'une session `Authorization: Bearer`, plus de l'en-tête `X-User` (ADR 0011).
- **UC12** est livré : les notifications partent en `POST` JSON vers `WASALNI_NOTIFICATION_URL`, avec le journal en
  repli (ADR 0013).

### 1.1 Limites Jira constatées

| Point | Constat | Adaptation |
|---|---|---|
| Board | `KAN board` est un board **simple** ; il ne gère pas les sprints Jira. | Les sprints sont portés par les étiquettes `sprint-1`, `sprint-2`, `sprint-3` et par ce document. |
| Story Points | Le projet n'expose pas de champ `Story Points`. | L'estimation est dans la description (`Estimation : N SP`) et dans l'étiquette `sp-N`. |
| Affectation | Les comptes Jira existent, mais aucune affectation n'est faite pour l'instant. | La répartition sera faite quand le groupe aura confirmé les binômes. |

### 1.2 Périmètre du TP

Le TP traite **uniquement le Sprint 1** :

- `KAN-6` — CH1, envoyer un message ;
- `KAN-7` — CH2, lire la conversation ;
- `KAN-11` — CH3, restreindre l'accès ;
- `KAN-8` — AV1, vérification de UC6 (déjà livré, aucun nouveau code).

Les autres stories restent au backlog et ne sont pas implémentées dans ce TP.

## 2. Fonctionnalité A — Chat avec le conducteur (UC14, prévu)

### 2.1 Objectif et acteurs

- **Objectif :** permettre au conducteur et à un passager d'échanger des messages texte à propos d'un trajet, avant ou
  après la réservation, sans exposer la conversation à un tiers.
- **Acteur principal :** Conducteur.
- **Acteur secondaire :** Passager (utilisateur authentifié).
- **Système secondaire :** Système de notification (UC12), pour l'option de notification de Sprint 2.

### 2.2 Règles métier

- Un **fil** est identifié par le couple `(trajet, conducteur, passager)`. Le conducteur discute séparément avec chaque
  passager.
- Un passager ne voit jamais le fil d'un autre passager.
- Seules les deux parties du fil peuvent lire et écrire ; un tiers reçoit `403`.
- Un passager peut contacter le conducteur **avant** ou **après** la réservation : le fil peut donc exister sans
  réservation. Le conducteur peut répondre à un fil existant ou contacter un passager qui a réservé.
- Un utilisateur ne peut pas s'écrire à lui-même (`400`).
- Le message est du texte brut : contenu obligatoire, espaces de début et de fin ignorés, longueur maximale de
  1 000 caractères. Aucune pièce jointe, aucun accusé de lecture, aucun fil de groupe.
- L'ordre de lecture est chronologique (du plus ancien au plus récent).
- L'identité de l'expéditeur vient de la session `Authorization: Bearer` ; le corps ne peut pas la falsifier.
- La notification du destinataire est **au mieux** et arrive en Sprint 2 : son échec ne remet pas en cause l'écriture.

### 2.3 Endpoints prévus

| Méthode | Route | Statut | Rôle |
|---|---|---|---|
| `POST` | `/rides/{id}/messages` | **prévu** | Envoyer un message ; le corps porte le destinataire et le contenu. |
| `GET` | `/rides/{id}/messages?with=<utilisateur>` | **prévu** | Lire le fil entre l'appelant et `with`. |

La pagination (`limit`, `before`) de CH4 utilise une limite par défaut de 50 (maximum 200) ; chaque page est rendue
du plus ancien au plus récent, en commençant par les messages les plus récents du fil.

### 2.4 Stories du chat

| Clé Jira | ID | Story | SP | Priorité | MoSCoW | Sprint | Statut |
|---|---|---|---:|---|---|---|---|
| `KAN-6` | CH1 | Envoyer un message sur un trajet | 3 | Haute | Must | 1 | À faire |
| `KAN-7` | CH2 | Lire la conversation d'un trajet | 2 | Haute | Must | 1 | À faire |
| `KAN-11` | CH3 | Restreindre l'accès au conducteur et au passager du fil | 3 | Haute | Must | 1 | À faire |
| `KAN-9` | CH4 | Paginer l'historique des messages | 2 | Moyenne | Should | 2 | À faire |
| `KAN-10` | CH5 | Notifier le destinataire d'un nouveau message (UC12) | 2 | Basse | Could | 2 | À faire |

### 2.5 Détail des stories

#### CH1 — Envoyer un message sur un trajet (`KAN-6`, 3 SP)

**En tant que** passager ou conducteur d'un trajet, **je veux** envoyer un message texte sur ce trajet, **afin de**
poser une question ou convenir d'un point de rendez-vous.

Critères d'acceptation :

- Étant donné un trajet existant et un expéditeur participant, quand il appelle `POST /rides/{id}/messages` avec un
  contenu non vide, alors l'API répond `201` et enregistre le message avec `ride_id`, expéditeur, destinataire et
  `created_at`.
- Étant donné un contenu vide ou dépassant 1 000 caractères, quand l'appel est fait, alors l'API répond `400` sans
  écriture.
- Étant donné un utilisateur qui n'est pas partie au fil, quand il tente d'écrire, alors l'API répond `403`.
- Étant donné un trajet inconnu, quand l'appel est fait, alors l'API répond `404`.
- Étant donné aucune session, quand l'appel est fait, alors l'API répond `401`.
- Un test d'intégration HTTP couvre le cas nominal et au moins un cas d'erreur.

#### CH2 — Lire la conversation d'un trajet (`KAN-7`, 2 SP)

**En tant que** participant à un fil, **je veux** relire les messages échangés sur ce trajet, **afin de** retrouver les
informations convenues.

Critères d'acceptation :

- Étant donné un fil existant, quand un participant appelle `GET /rides/{id}/messages?with=<utilisateur>`, alors l'API
  répond `200` avec les messages du plus ancien au plus récent.
- Étant donné un fil vide, quand un participant le lit, alors l'API répond `200` avec une liste vide.
- Étant donné un utilisateur hors du fil, quand il lit, alors l'API répond `403`.
- Étant donné un trajet ou un correspondant inconnu, alors `404`.
- Étant donné aucune session, alors `401`.
- Test d'intégration HTTP sur base temporaire.

#### CH3 — Restreindre l'accès au conducteur et au passager du fil (`KAN-11`, 3 SP)

**En tant que** passager, **je veux** que seul le conducteur et moi puissions accéder à notre fil, **afin de** protéger
la confidentialité de nos échanges.

Critères d'acceptation :

- Étant donné deux passagers du même trajet, quand l'un tente de lire le fil de l'autre, alors `403` et aucun message
  n'est révélé.
- Étant donné un conducteur, quand il ouvre le fil d'un passager, alors il voit uniquement les messages de ce fil.
- Étant donné un utilisateur qui n'est ni le conducteur ni le passager, quand il tente d'écrire ou de lire, alors `403`.
- Étant donné un utilisateur qui tente de s'écrire à lui-même, alors `400`.
- Étant donné le fil d'un autre trajet, quand un participant tente d'y accéder via l'ID du trajet courant, alors `404`.
- Tests HTTP couvrant les tentatives d'accès croisé.

**Règle appliquée :** dans `EnvoyerMessage` comme dans `LireConversation`, le passager du couple doit avoir réservé le
trajet ou le fil doit déjà exister ; un tiers reçoit `403`, un trajet inconnu `404`, et l'auto-message `400`.
`MessageRepository.ParFil` filtre sur le trajet et le couple, donc les messages d'un autre trajet ou d'un autre fil ne
sont jamais renvoyés.

#### CH4 — Paginer l'historique des messages (`KAN-9`, 2 SP)

**En tant que** participant à une conversation longue, **je veux** paginer l'historique des messages, **afin de**
charger les échanges sans tout récupérer d'un coup.

Critères d'acceptation :

- `GET /rides/{id}/messages?with=<utilisateur>&limit=50&before=<curseur>` renvoie
  `{"messages":[...],"next_cursor":"..."}` (curseur `null` sur la dernière page), au plus `limit` messages.
- Chaque page est triée du plus ancien au plus récent ; la première page contient les messages les plus récents, et
  `before=<next_cursor>` demande les messages plus anciens, sans doublon ni trou.
- `limit` par défaut 50, maximum 200 ; valeur invalide → `400`.
- Curseur invalide → `400`.
- Les messages restent ordonnés de façon stable.
- Test d'intégration avec au moins 3 pages.

#### CH5 — Notifier le destinataire d'un nouveau message (`KAN-10`, 2 SP)

**En tant que** destinataire d'un message, **je veux** être notifié lorsqu'un nouveau message arrive, **afin de**
répondre rapidement.

Critères d'acceptation :

- Après l'écriture d'un message, un événement `message_received` est envoyé au système de notification (UC12) avec
  trajet, expéditeur, destinataire et identifiant du message.
- L'échec de la notification ne remet pas en cause l'écriture : le message reste enregistré et l'API répond `201`.
- Sans `WASALNI_NOTIFICATION_URL`, le journal sert de repli (ADR 0013).
- Test du contenu de l'événement et du repli.

## 3. Fonctionnalité B — Avis, extension de UC6 (prévu)

### 3.1 Principe de réutilisation

**UC6 est déjà livré et ne doit pas être dupliqué.**

- L'écriture reste `POST /rides/{id}/ratings` : note de 1 à 5, commentaire facultatif, cible obligatoire.
- Le trajet doit être `COMPLETED` (UC11).
- Une évaluation par couple `(trajet, évaluateur, cible)` ; aucune modification ni suppression.
- Un passager évalue le conducteur ; le conducteur évalue un passager ; pas d'auto-évaluation ni d'avis entre passagers.
- La moyenne est calculée à la lecture et arrondie à une décimale (ADR 0010).
- **Ne pas créer** `POST /rides/{id}/reviews` : ce serait un second chemin d'écriture inutile et contradictoire.

### 3.2 Endpoints prévus

| Méthode | Route | Statut | Rôle |
|---|---|---|---|
| `POST` | `/rides/{id}/ratings` | **livré (UC6)** | Déposer un avis. |
| `GET` | `/rides/{id}/reviews` | **prévu** | Lister les avis d'un trajet terminé. |
| `GET` | `/users/{id}/reviews` | **prévu** | Lister les avis reçus par un utilisateur, avec moyenne et nombre. |

### 3.3 Stories des avis

| Clé Jira | ID | Story | SP | Priorité | MoSCoW | Sprint | Statut |
|---|---|---|---:|---|---|---|---|
| `KAN-8` | AV1 | Noter l'autre partie après la fin du trajet (UC6 déjà livré) | 3 | Haute | Must | 1 | Terminé(e) |
| `KAN-13` | AV2 | Voir la note moyenne d'un conducteur | 2 | Haute | Must | 2 | À faire |
| `KAN-14` | AV3 | Lister les avis reçus sur un profil | 3 | Haute | Must | 2 | À faire |
| `KAN-12` | AV4 | Lister les avis d'un trajet | 2 | Moyenne | Should | 2 | À faire |
| `KAN-15` | AV5 | Signaler un avis inapproprié | 3 | Basse | Could | 3 | À faire |

### 3.4 Détail des stories

#### AV1 — Noter l'autre partie après la fin du trajet (`KAN-8`, 3 SP, déjà livré)

**En tant que** conducteur ou passager d'un trajet terminé, **je veux** noter l'autre partie, **afin de** partager mon
expérience.

Ce ticket ne demande **aucun nouveau code** : il vérifie le comportement livré par UC6 et sert de base aux stories
AV2–AV4.

Critères d'acceptation (vérifiés) :

- `POST /rides/{id}/ratings` accepte une note de 1 à 5 et un commentaire facultatif.
- Le trajet doit être `COMPLETED` (UC11).
- Une seule évaluation par couple et par trajet.
- Conducteur et passager peuvent s'évaluer ; pas d'auto-évaluation ni d'avis entre passagers.
- Un non-participant reçoit `403`.
- La moyenne est exposée dans `GET /rides/{id}` (ADR 0010).
- Les tests existants couvrent le cas nominal et les erreurs.

#### AV2 — Voir la note moyenne d'un conducteur (`KAN-13`, 2 SP)

**En tant que** passager, **je veux** voir la note moyenne d'un conducteur, **afin de** décider si je réserve une place.

Critères d'acceptation :

- `GET /users/{id}/reviews` renvoie `average`, `count` et la liste paginée des avis reçus.
- La moyenne est arrondie à une décimale et vaut `null` (ou 0) sans avis, avec `count = 0`.
- Un utilisateur inconnu → `404`.
- Aucune session → `401`.
- La moyenne est calculée à la lecture, sans dénormalisation (ADR 0010).
- Test d'intégration HTTP.

#### AV3 — Lister les avis reçus sur un profil (`KAN-14`, 3 SP)

**En tant que** conducteur, **je veux** consulter les avis reçus sur mon profil, **afin de** suivre ma réputation.

Critères d'acceptation :

- `GET /users/{id}/reviews` renvoie les avis avec note, commentaire, trajet, auteur et date, du plus récent au plus
  ancien.
- Pagination `limit`/`before` ; `limit` par défaut 50, maximum 200 ; valeurs invalides → `400`.
- Un profil sans avis renvoie une liste vide et `count = 0`.
- Un utilisateur inconnu → `404` ; aucune session → `401`.
- Test d'intégration avec plusieurs avis et plusieurs pages.

#### AV4 — Lister les avis d'un trajet (`KAN-12`, 2 SP)

**En tant que** participant à un trajet terminé, **je veux** voir les avis déposés sur ce trajet, **afin de**
comprendre les évaluations échangées.

Critères d'acceptation :

- `GET /rides/{id}/reviews` renvoie les avis du trajet avec note, commentaire, auteur, cible et date.
- Un trajet non terminé → `409` ; un trajet inconnu → `404`.
- Un utilisateur non participant → `403`.
- Aucune session → `401`.
- Test d'intégration HTTP.

#### AV5 — Signaler un avis inapproprié (`KAN-15`, 3 SP)

**En tant que** utilisateur, **je veux** signaler un avis inapproprié, **afin de** limiter les contenus abusifs.

Critères d'acceptation :

- `POST /reviews/{id}/report` avec un motif non vide crée un signalement (`201`).
- Un utilisateur ne peut signaler qu'une fois le même avis (`409` au doublon).
- Avis inconnu → `404` ; aucune session → `401`.
- Le signalement ne supprime pas l'avis.
- Test d'intégration HTTP.

## 4. Plan de sprints

La durée d'un sprint est **d'une semaine**. Le board Jira ne gérant pas les sprints, les étiquettes
`sprint-1`, `sprint-2` et `sprint-3` portent le découpage.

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

### Sprint 2 — Avis lisibles et chat complété

**Objectif :** « Les avis sont consultables (moyenne, profil, trajet) et le chat devient paginé et notifié. »

| Clé | Story | SP |
|---|---|---:|
| `KAN-13` | AV2 — Note moyenne | 2 |
| `KAN-14` | AV3 — Avis reçus sur un profil | 3 |
| `KAN-12` | AV4 — Avis d'un trajet | 2 |
| `KAN-9` | CH4 — Pagination | 2 |
| `KAN-10` | CH5 — Notification | 2 |

**Charge : 11 SP.**

### Sprint 3 — Modération

**Objectif :** « Un avis inapproprié peut être signalé sans être supprimé. »

| Clé | Story | SP |
|---|---|---:|
| `KAN-15` | AV5 — Signaler un avis | 3 |

**Charge : 3 SP.**

### Backlog ordonné

| Ordre | Clé | Story | SP | Sprint | Statut |
|---:|---|---|---:|---|---|
| 1 | `KAN-6` | CH1 — Envoyer un message | 3 | 1 | À faire |
| 2 | `KAN-7` | CH2 — Lire la conversation | 2 | 1 | À faire |
| 3 | `KAN-11` | CH3 — Restreindre l'accès | 3 | 1 | À faire |
| 4 | `KAN-8` | AV1 — Vérifier UC6 | 3 | 1 | Terminé(e) |
| 5 | `KAN-13` | AV2 — Note moyenne | 2 | 2 | À faire |
| 6 | `KAN-14` | AV3 — Avis reçus sur un profil | 3 | 2 | À faire |
| 7 | `KAN-12` | AV4 — Avis d'un trajet | 2 | 2 | À faire |
| 8 | `KAN-9` | CH4 — Pagination | 2 | 2 | À faire |
| 9 | `KAN-10` | CH5 — Notification | 2 | 2 | À faire |
| 10 | `KAN-15` | AV5 — Signaler un avis | 3 | 3 | À faire |

## 5. Workflow Jira

Toute story suit l'ordre strict :

`À faire` → `En cours` → `Revue en cours` → `Terminé(e)`

- Le passage à `En cours` se fait au démarrage du travail, quand la branche et le ticket sont pris.
- Le passage à `Revue en cours` se fait à l'ouverture de la PR.
- Le passage à `Terminé(e)` se fait après revue, CI verte et merge.
- **Aucun passage direct de `À faire` à `Terminé(e)`** : l'historique Jira doit montrer les étapes intermédiaires.
- `KAN-8` a été remis dans le circuit pour montrer la séquence complète ; les stories du TP suivront le même chemin.

## 6. Definition of Done

Une story est terminée lorsque :

1. tous ses critères d'acceptation sont satisfaits ;
2. le code est relu par un autre membre du groupe ;
3. `go vet ./...` passe ;
4. `gofmt -l .` ne renvoie rien ;
5. `go test -race ./...` passe en CI ;
6. les tests couvrent le domaine, l'application, l'infrastructure et HTTP selon la story ;
7. la documentation est à jour (README, architecture ou ADR si une décision est prise) ;
8. la PR est mergée avec la clé Jira dans le titre, sans push direct sur `main` ;
9. aucun ticket voisin ne régresse (UC6, UC11, UC13 et UC12 restent verts).

## 7. Correspondance Jira

| Élément | Clé |
|---|---|
| Epic chat | `KAN-5` |
| Epic avis | `KAN-4` |
| Story CH1 | `KAN-6` |
| Story CH2 | `KAN-7` |
| Story CH3 | `KAN-11` |
| Story CH4 | `KAN-9` |
| Story CH5 | `KAN-10` |
| Story AV1 | `KAN-8` |
| Story AV2 | `KAN-13` |
| Story AV3 | `KAN-14` |
| Story AV4 | `KAN-12` |
| Story AV5 | `KAN-15` |

Les affectations aux membres du groupe ne sont pas encore posées dans Jira : elles seront faites après confirmation
des binômes. Chaque commit et chaque PR porteront la clé de la story traitée.
