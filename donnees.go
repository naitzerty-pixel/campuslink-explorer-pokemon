package main

import (
	"encoding/json"
	"log"
	"os"
	"sort"
	"sync"
	"time"
)

// dureeCache : temps pendant lequel la liste des Pokémon est gardée en mémoire.
const dureeCache = 10 * time.Minute

// fichierSecours : la dernière copie connue de la liste (si l'API tombe).
const fichierSecours = "data/secours.json"

// secoursActif : false avec -sans-secours, pour montrer les pages 502 et 504.
var secoursActif = true

// Le cache. Le verrou empêche deux visiteurs de le modifier en même temps.
var (
	cacheMu      sync.Mutex
	cache        []Pokemon
	cacheDate    time.Time
	cacheSecours bool // true : la liste vient de la copie de secours
)

// collection renvoie tous les Pokémon et dit s'ils viennent de la copie de secours.
//  1. Si le cache a moins de 10 minutes, on le renvoie.
//  2. Sinon on appelle l'API et on garde la réponse (plus une copie sur le disque).
//  3. Si l'API est en panne : l'ancien cache, sinon la copie de secours, sinon une erreur.
func collection() ([]Pokemon, bool, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()

	if cache != nil && time.Since(cacheDate) < dureeCache {
		return cache, cacheSecours, nil
	}

	liste, err := chargerPokemons()
	if err == nil {
		cache, cacheDate, cacheSecours = liste, time.Now(), false
		sauverSecours(liste)
		return cache, false, nil
	}
	log.Println("API indisponible :", err)

	if cache != nil {
		return cache, cacheSecours, nil // un peu ancien, mais mieux que rien
	}
	if secoursActif {
		if copie, errCopie := lireSecours(); errCopie == nil {
			cache, cacheDate, cacheSecours = copie, time.Now(), true
			return cache, true, nil
		}
	}
	return nil, false, err
}

// sauverSecours écrit la liste dans data/secours.json.
func sauverSecours(liste []Pokemon) {
	contenu, err := json.Marshal(liste)
	if err == nil {
		err = os.WriteFile(fichierSecours, contenu, 0o644)
	}
	if err != nil {
		log.Println("copie de secours :", err)
	}
}

// lireSecours lit la liste enregistrée dans data/secours.json.
func lireSecours() ([]Pokemon, error) {
	contenu, err := os.ReadFile(fichierSecours)
	if err != nil {
		return nil, err
	}
	var liste []Pokemon
	err = json.Unmarshal(contenu, &liste)
	return liste, err
}

// La liste des types change très rarement : on la charge une seule fois.
var (
	typesMu    sync.Mutex
	typesCache []TypeAPI
)

// listeTypesAPI renvoie les 18 types de la route /types.
func listeTypesAPI() ([]TypeAPI, error) {
	typesMu.Lock()
	defer typesMu.Unlock()
	if typesCache != nil {
		return typesCache, nil
	}
	liste, err := chargerTypes()
	if err != nil {
		return nil, err
	}
	typesCache = liste
	return liste, nil
}

// trouver cherche un Pokémon par son numéro.
func trouver(liste []Pokemon, id int) (Pokemon, bool) {
	for _, p := range liste {
		if p.ID == id {
			return p, true
		}
	}
	return Pokemon{}, false
}

// listeTypes renvoie les types présents dans la liste, sans doublon, triés.
func listeTypes(liste []Pokemon) []string {
	vus := map[string]bool{}
	types := []string{}
	for _, p := range liste {
		for _, t := range p.Types {
			if !vus[t.Nom] {
				vus[t.Nom] = true
				types = append(types, t.Nom)
			}
		}
	}
	sort.Strings(types)
	return types
}

// nbGenerations renvoie le numéro de la dernière génération.
func nbGenerations(liste []Pokemon) int {
	n := 0
	for _, p := range liste {
		n = max(n, p.Generation)
	}
	return n
}
