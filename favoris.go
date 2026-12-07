package main

import (
	"encoding/json"
	"os"
	"sort"
	"sync"
)

// fichierFavoris : la liste commune des favoris, enregistrée sur le serveur.
const fichierFavoris = "data/favoris.json"

// favorisMu : deux visiteurs ne doivent pas écrire le fichier en même temps.
var favorisMu sync.Mutex

// lireFavoris renvoie l'ensemble des numéros en favoris.
func lireFavoris() (map[int]bool, error) {
	favorisMu.Lock()
	defer favorisMu.Unlock()
	return lireFichierFavoris()
}

// lireFichierFavoris lit le fichier (sans prendre le verrou : l'appelant l'a déjà).
func lireFichierFavoris() (map[int]bool, error) {
	favoris := map[int]bool{}
	contenu, err := os.ReadFile(fichierFavoris)
	if os.IsNotExist(err) {
		return favoris, nil // pas encore de favoris
	}
	if err != nil {
		return favoris, err
	}
	var ids []int
	if err := json.Unmarshal(contenu, &ids); err != nil {
		return favoris, err
	}
	for _, id := range ids {
		favoris[id] = true
	}
	return favoris, nil
}

// modifierFavori ajoute ou retire un numéro, puis réécrit le fichier.
func modifierFavori(id int, ajouter bool) error {
	favorisMu.Lock()
	defer favorisMu.Unlock()

	favoris, err := lireFichierFavoris()
	if err != nil {
		return err
	}
	if ajouter {
		favoris[id] = true
	} else {
		delete(favoris, id)
	}

	ids := []int{}
	for i := range favoris {
		ids = append(ids, i)
	}
	sort.Ints(ids)
	contenu, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	return os.WriteFile(fichierFavoris, contenu, 0o644)
}
