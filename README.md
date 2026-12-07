# CampusLink Explorer — Pokémon

Projet B1 Ynov Nanterre, module « Développement Web & Consommation d'API ».

## Lancer le projet

```bash
go run .
```

Puis ouvrir <http://localhost:8080>. Tests automatisés : `go test ./...`

Options utiles pour la démonstration :

| Option | Rôle |
|--------|------|
| `-adresse localhost:9000` | changer le port |
| `-api http://127.0.0.1:1` | simuler une API en panne |
| `-delai 1ms` | simuler une API trop lente |
| `-sans-secours` | ne pas utiliser la copie de secours (pour voir 502 et 504) |

## Organisation du code

| Fichier | Contenu |
|---------|---------|
| `main.go` | le serveur, les routes du site et une fonction par page |
| `api.go` | les structures Go des Pokémon et les 4 appels à l'API |
| `donnees.go` | le cache de 10 minutes et la copie de secours |
| `catalogue.go` | recherche, filtres, tri et pagination |
| `graphique.go` | le calcul des graphiques SVG |
| `favoris.go` | les favoris, enregistrés dans `data/favoris.json` |
| `catalogue_test.go` | les tests automatisés |

## 4. L'API utilisée

**Tyradex** — <https://tyradex.app> — API Pokémon en français, sans clé.

| Route de l'API | Utilisation sur le site |
|----------------|-------------------------|
| `GET /api/v1/pokemon` (1 025 Pokémon, un seul appel) | la collection : accueil, Pokédex, statistiques, comparateur, favoris, découverte |
| `GET /api/v1/pokemon/{id}` | le détail d'un Pokémon sur sa fiche |
| `GET /api/v1/types` (18 types) | retrouver le numéro du type principal du Pokémon |
| `GET /api/v1/types/{id}` | le nombre de Pokémon qui partagent ce type, sur la fiche |

La recherche, les filtres, le tri et la pagination sont programmés en Go : le site n'utilise pas de filtre de l'API.

Particularité : pour un numéro inconnu, l'API répond **200** avec `{"status": 404}`. Le site le repère (le numéro reçu reste à 0) et affiche sa propre page 404. Le Pokémon n° 0 (« MissingNo. », un bug des premiers jeux) est retiré de la liste.

## 5. Scénario de test

| # | Requête | Situation | Résultat attendu | Résultat obtenu |
|---|---------|-----------|------------------|-----------------|
| 1 | `/` | API disponible | 200, chiffres du Pokédex | 200, 1025 Pokémon, 18 types, 9 générations |
| 2 | `/catalogue?q=PIKA&type=Électrik&tri=stats-desc&parpage=10` | recherche en majuscules + filtre + tri | 200, Pikachu | 200, 1 résultat : Pikachu |
| 3 | lien « Suivant » de `/catalogue?gen=1&parpage=10` | page 2 | les critères restent dans l'adresse | `/catalogue?gen=1&page=2&parpage=10` |
| 4 | `/catalogue?q=zzzzzz` | aucun résultat | 200, message « Aucun Pokémon » | 200, message affiché |
| 5 | `/catalogue?parpage=15` | paramètre invalide | 400 | 400 |
| 6 | `/catalogue?statmin=abc` | paramètre invalide | 400 | 400 |
| 7 | `/catalogue?page=999` | page trop loin | 404 | 404 |
| 8 | `/pokemon/abc` | numéro invalide | 400 | 400 |
| 9 | `/pokemon/99999` | Pokémon inconnu | 404 | 404 |
| 10 | `/existe-pas` | adresse inconnue | 404 | 404 |
| 11 | `/comparer?a=1&b=x` | paramètre invalide | 400 | 400 |
| 12 | clic sur « ☆ Ajouter » | ajout d'un favori | retour sur la même page, bouton « ★ Favori » | OK, `data/favoris.json` mis à jour |
| 13 | `/` avec `-api http://127.0.0.1:1` | API coupée, copie présente | 200 + bandeau « copie locale » | 200 + bandeau |
| 14 | `/` avec `-api http://127.0.0.1:1 -sans-secours` | API coupée, pas de copie | 502 | 502 |
| 15 | `/` avec `-delai 1ms -sans-secours` | API trop lente | 504 | 504 |
| 16 | `go test ./...` | tests automatisés | tous passent | `ok explorer` |

## 6. Qui a fait quoi, et l'usage de l'IA

- **Noa Thibault** : projet réalisé seul — reprise du projet Rick and Morty, choix des fonctionnalités, demandes à l'IA, relecture du code, tests et rendu.

**Usage de l'IA :** j'ai utilisé Claude (Anthropic) pour adapter mon projet Rick and Morty à une API Pokémon. Claude a proposé l'API Tyradex et a généré le code Go, les templates et le CSS. Je lui ai demandé une version simplifiée, au niveau d'un Bachelor 1 (sans génériques, avec un cache simple et des commentaires sur chaque étape), pour pouvoir comprendre et expliquer tout le code. J'ai relu les fichiers, testé les pages dans le navigateur, et vérifié le fonctionnement avec le scénario de test ci-dessus et `go test`.

## Source des données

Données : [API Tyradex](https://tyradex.app). Pokémon est une marque de Nintendo, Game Freak et The Pokémon Company. Usage pédagogique.
