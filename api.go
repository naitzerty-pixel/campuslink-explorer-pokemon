package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Nom : le nom d'un Pokémon (ou d'un type) en trois langues.
type Nom struct {
	FR string `json:"fr"`
	EN string `json:"en"`
	JP string `json:"jp"`
}

// Type : un type du Pokémon (Feu, Eau...) et son icône.
type Type struct {
	Nom   string `json:"name"`
	Image string `json:"image"`
}

// Talent : un talent du Pokémon. Cache vaut true pour un talent caché.
type Talent struct {
	Nom   string `json:"name"`
	Cache bool   `json:"tc"`
}

// Stats : les statistiques de base.
type Stats struct {
	PV      int `json:"hp"`
	Attaque int `json:"atk"`
	Defense int `json:"def"`
	AttSpe  int `json:"spe_atk"`
	DefSpe  int `json:"spe_def"`
	Vitesse int `json:"vit"`
}

// Sprites : les images du Pokémon (normale et chromatique).
type Sprites struct {
	Normal      string `json:"regular"`
	Chromatique string `json:"shiny"`
}

// Etape : un Pokémon de la chaîne d'évolution.
type Etape struct {
	ID        int    `json:"pokedex_id"`
	Nom       string `json:"name"`
	Condition string `json:"condition"`
}

// Evolution : les évolutions d'avant et d'après.
type Evolution struct {
	Avant []Etape `json:"pre"`
	Apres []Etape `json:"next"`
}

// Sexe : le pourcentage de mâles et de femelles.
type Sexe struct {
	Male    float64 `json:"male"`
	Femelle float64 `json:"female"`
}

// Resistance : l'effet d'un type d'attaque sur le Pokémon (×2, ×0.5...).
type Resistance struct {
	Nom            string  `json:"name"`
	Multiplicateur float64 `json:"multiplier"`
}

// Pokemon : un Pokémon de l'API Tyradex (route /pokemon).
type Pokemon struct {
	ID          int          `json:"pokedex_id"`
	Generation  int          `json:"generation"`
	Categorie   string       `json:"category"`
	Nom         Nom          `json:"name"`
	Sprites     Sprites      `json:"sprites"`
	Types       []Type       `json:"types"`
	Talents     []Talent     `json:"talents"`
	Stats       Stats        `json:"stats"`
	Resistances []Resistance `json:"resistances"`
	Evolution   *Evolution   `json:"evolution"` // nil : le Pokémon n'évolue pas
	Taille      string       `json:"height"`
	Poids       string       `json:"weight"`
	Sexe        *Sexe        `json:"sexe"` // nil : Pokémon asexué
	TauxCapture int          `json:"catch_rate"`
}

// TypeAPI : un type, tel que le renvoient les routes /types et /types/{id}.
type TypeAPI struct {
	ID       int       `json:"id"`
	Nom      Nom       `json:"name"`
	Image    string    `json:"sprites"`
	Pokemons []Pokemon `json:"pokemons"` // seulement sur /types/{id}
}

// client : abandonne si l'API ne répond pas à temps (modifiable avec -delai).
var client = &http.Client{Timeout: 10 * time.Second}

// apiBase : l'adresse de l'API (modifiable avec -api pour simuler une panne).
var apiBase = "https://tyradex.app/api/v1"

// ErrIntrouvable : l'élément demandé n'existe pas (on affichera 404).
var ErrIntrouvable = errors.New("element introuvable")

// lireJSON appelle une adresse et décode le JSON reçu dans v.
func lireJSON(adresse string, v any) error {
	resp, err := client.Get(adresse)
	if err != nil {
		return err // on garde l'erreur telle quelle pour reconnaître un délai dépassé
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrIntrouvable
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("l'API a répondu %d pour %s", resp.StatusCode, adresse)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// Route 1 : tous les Pokémon, en un seul appel.
func chargerPokemons() ([]Pokemon, error) {
	var liste []Pokemon
	if err := lireJSON(apiBase+"/pokemon", &liste); err != nil {
		return nil, err
	}
	// Le numéro 0 est « MissingNo. », un bug des premiers jeux : on l'enlève.
	pokemons := []Pokemon{}
	for _, p := range liste {
		if p.ID >= 1 {
			pokemons = append(pokemons, p)
		}
	}
	return pokemons, nil
}

// Route 2 : le détail d'un Pokémon.
// Attention : pour un numéro inconnu, l'API répond 200 avec {"status": 404}.
// Dans ce cas il n'y a pas de pokedex_id, donc p.ID reste à 0.
func chargerPokemon(id int) (Pokemon, error) {
	var p Pokemon
	err := lireJSON(apiBase+"/pokemon/"+strconv.Itoa(id), &p)
	if err == nil && p.ID == 0 {
		return p, ErrIntrouvable
	}
	return p, err
}

// Route 3 : la liste des 18 types (numéro, nom et icône).
func chargerTypes() ([]TypeAPI, error) {
	var liste []TypeAPI
	err := lireJSON(apiBase+"/types", &liste)
	return liste, err
}

// Route 4 : le détail d'un type, avec tous les Pokémon de ce type.
func chargerType(id int) (TypeAPI, error) {
	var t TypeAPI
	err := lireJSON(apiBase+"/types/"+strconv.Itoa(id), &t)
	if err == nil && t.Nom.FR == "" {
		return t, ErrIntrouvable
	}
	return t, err
}

// Total : la somme des six statistiques de base.
func (p Pokemon) Total() int {
	s := p.Stats
	return s.PV + s.Attaque + s.Defense + s.AttSpe + s.DefSpe + s.Vitesse
}

// TypesTexte : les types séparés par « / », par exemple « Plante / Poison ».
func (p Pokemon) TypesTexte() string {
	noms := []string{}
	for _, t := range p.Types {
		noms = append(noms, t.Nom)
	}
	return strings.Join(noms, " / ")
}

// AUnType dit si le Pokémon a ce type.
func (p Pokemon) AUnType(nom string) bool {
	for _, t := range p.Types {
		if t.Nom == nom {
			return true
		}
	}
	return false
}

// CleSexe : "asexue", "male", "femelle" ou "mixte" (utilisé par le filtre).
func (p Pokemon) CleSexe() string {
	if p.Sexe == nil {
		return "asexue"
	}
	if p.Sexe.Femelle == 0 {
		return "male"
	}
	if p.Sexe.Male == 0 {
		return "femelle"
	}
	return "mixte"
}

// SexeFR : le sexe, écrit pour l'affichage.
func (p Pokemon) SexeFR() string {
	switch p.CleSexe() {
	case "asexue":
		return "Asexué"
	case "male":
		return "Toujours mâle"
	case "femelle":
		return "Toujours femelle"
	}
	return fmt.Sprintf("%g %% mâle, %g %% femelle", p.Sexe.Male, p.Sexe.Femelle)
}

// Faiblesses : les types d'attaque qui font plus de dégâts que la normale.
func (p Pokemon) Faiblesses() []Resistance {
	res := []Resistance{}
	for _, r := range p.Resistances {
		if r.Multiplicateur > 1 {
			res = append(res, r)
		}
	}
	return res
}

// Resiste : les types d'attaque qui font moins de dégâts (0 = immunité).
func (p Pokemon) Resiste() []Resistance {
	res := []Resistance{}
	for _, r := range p.Resistances {
		if r.Multiplicateur < 1 {
			res = append(res, r)
		}
	}
	return res
}

// Texte : le multiplicateur écrit à la française, par exemple « ×0,5 ».
func (r Resistance) Texte() string {
	return "×" + strings.Replace(fmt.Sprintf("%g", r.Multiplicateur), ".", ",", 1)
}
