package main

import (
	"errors"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// ErrPageInconnue : numéro de page plus grand que le nombre de pages (404).
var ErrPageInconnue = errors.New("page inconnue")

const parPageDefaut = 20

var (
	sexesValides = []string{"mixte", "male", "femelle", "asexue"}
	trisValides  = []string{"id", "nom", "nom-desc", "stats", "stats-desc"}
)

// Criteres : tout ce que le visiteur a choisi dans le formulaire du catalogue.
type Criteres struct {
	Recherche  string
	Generation int // 0 : toutes
	Type       string
	Sexe       string
	StatMin    int // -1 : pas de minimum
	StatMax    int // -1 : pas de maximum
	Tri        string
	ParPage    int
	Page       int
}

// lireCriteres lit et vérifie les paramètres de l'adresse.
// Une valeur inattendue renvoie une erreur : le serveur répondra 400.
func lireCriteres(v url.Values, types []string) (Criteres, error) {
	c := Criteres{StatMin: -1, StatMax: -1, Tri: "id", ParPage: parPageDefaut, Page: 1}

	c.Recherche = strings.TrimSpace(v.Get("q"))
	if len(c.Recherche) > 100 {
		return c, errors.New("La recherche ne doit pas dépasser 100 caractères.")
	}

	if g := v.Get("gen"); g != "" {
		n, err := strconv.Atoi(g)
		if err != nil || n < 1 || n > 9 {
			return c, errors.New("La génération doit être un nombre entre 1 et 9.")
		}
		c.Generation = n
	}

	c.Type = v.Get("type")
	if c.Type != "" && !slices.Contains(types, c.Type) {
		return c, errors.New("Type inconnu.")
	}

	c.Sexe = v.Get("sexe")
	if c.Sexe != "" && !slices.Contains(sexesValides, c.Sexe) {
		return c, errors.New("Sexe inconnu.")
	}

	var err error
	if c.StatMin, err = lireEntier(v.Get("statmin")); err != nil {
		return c, errors.New("Le total minimum doit être un entier entre 0 et 1000.")
	}
	if c.StatMax, err = lireEntier(v.Get("statmax")); err != nil {
		return c, errors.New("Le total maximum doit être un entier entre 0 et 1000.")
	}
	if c.StatMin >= 0 && c.StatMax >= 0 && c.StatMin > c.StatMax {
		return c, errors.New("Le total minimum est plus grand que le maximum.")
	}

	if t := v.Get("tri"); t != "" {
		if !slices.Contains(trisValides, t) {
			return c, errors.New("Ordre de tri inconnu.")
		}
		c.Tri = t
	}

	if pp := v.Get("parpage"); pp != "" {
		n, err := strconv.Atoi(pp)
		if err != nil || (n != 10 && n != 20 && n != 30) {
			return c, errors.New("Le nombre de Pokémon par page doit être 10, 20 ou 30.")
		}
		c.ParPage = n
	}

	if p := v.Get("page"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 {
			return c, errors.New("Le numéro de page doit être un entier positif.")
		}
		c.Page = n
	}
	return c, nil
}

// lireEntier lit un entier entre 0 et 1000 ; un texte vide donne -1.
func lireEntier(texte string) (int, error) {
	texte = strings.TrimSpace(texte)
	if texte == "" {
		return -1, nil
	}
	n, err := strconv.Atoi(texte)
	if err != nil || n < 0 || n > 1000 {
		return 0, errors.New("entier invalide")
	}
	return n, nil
}

// contient cherche q (déjà en minuscules) dans texte, sans tenir compte des majuscules.
func contient(texte, q string) bool {
	return strings.Contains(strings.ToLower(texte), q)
}

// filtrer garde les Pokémon qui respectent tous les critères.
func filtrer(liste []Pokemon, c Criteres) []Pokemon {
	q := strings.ToLower(c.Recherche)
	res := []Pokemon{}
	for _, p := range liste {
		if q != "" && !contient(p.Nom.FR, q) && !contient(p.Nom.EN, q) && !contient(p.Categorie, q) {
			continue
		}
		if c.Generation != 0 && p.Generation != c.Generation {
			continue
		}
		if c.Type != "" && !p.AUnType(c.Type) {
			continue
		}
		if c.Sexe != "" && p.CleSexe() != c.Sexe {
			continue
		}
		if c.StatMin >= 0 && p.Total() < c.StatMin {
			continue
		}
		if c.StatMax >= 0 && p.Total() > c.StatMax {
			continue
		}
		res = append(res, p)
	}
	return res
}

// trier range la liste selon l'ordre choisi ; à égalité, par numéro.
func trier(liste []Pokemon, tri string) {
	sort.SliceStable(liste, func(i, j int) bool {
		a, b := liste[i], liste[j]
		switch tri {
		case "nom":
			if a.Nom.FR != b.Nom.FR {
				return strings.ToLower(a.Nom.FR) < strings.ToLower(b.Nom.FR)
			}
		case "nom-desc":
			if a.Nom.FR != b.Nom.FR {
				return strings.ToLower(a.Nom.FR) > strings.ToLower(b.Nom.FR)
			}
		case "stats":
			if a.Total() != b.Total() {
				return a.Total() < b.Total()
			}
		case "stats-desc":
			if a.Total() != b.Total() {
				return a.Total() > b.Total()
			}
		}
		return a.ID < b.ID
	})
}

// paginer renvoie la page demandée et le nombre de pages.
func paginer(liste []Pokemon, page, parPage int) ([]Pokemon, int, error) {
	nbPages := (len(liste) + parPage - 1) / parPage
	if nbPages == 0 {
		nbPages = 1 // une page vide, avec le message « aucun résultat »
	}
	if page > nbPages {
		return nil, nbPages, ErrPageInconnue
	}
	debut := (page - 1) * parPage
	fin := min(debut+parPage, len(liste))
	return liste[debut:fin], nbPages, nil
}

// valeurs remet les critères sous forme de paramètres d'adresse
// (sans les valeurs par défaut, pour garder des adresses courtes).
func (c Criteres) valeurs() url.Values {
	v := url.Values{}
	if c.Recherche != "" {
		v.Set("q", c.Recherche)
	}
	if c.Generation != 0 {
		v.Set("gen", strconv.Itoa(c.Generation))
	}
	if c.Type != "" {
		v.Set("type", c.Type)
	}
	if c.Sexe != "" {
		v.Set("sexe", c.Sexe)
	}
	if c.StatMin >= 0 {
		v.Set("statmin", strconv.Itoa(c.StatMin))
	}
	if c.StatMax >= 0 {
		v.Set("statmax", strconv.Itoa(c.StatMax))
	}
	if c.Tri != "id" {
		v.Set("tri", c.Tri)
	}
	return v
}

// URL : l'adresse d'une page du catalogue, avec les mêmes critères.
func (c Criteres) URL(page int) string {
	v := c.valeurs()
	if c.ParPage != parPageDefaut {
		v.Set("parpage", strconv.Itoa(c.ParPage))
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/catalogue"
	}
	return "/catalogue?" + v.Encode()
}

// URLCSV : l'adresse de l'export CSV de toute la sélection.
func (c Criteres) URLCSV() string {
	v := c.valeurs()
	if len(v) == 0 {
		return "/catalogue.csv"
	}
	return "/catalogue.csv?" + v.Encode()
}

// Option : une ligne d'une liste déroulante du formulaire.
type Option struct {
	Valeur  string
	Libelle string
	Choisi  bool
}

// options fabrique une liste déroulante à partir de paires valeur, libellé.
func options(choisi string, paires ...string) []Option {
	res := []Option{}
	for i := 0; i+1 < len(paires); i += 2 {
		res = append(res, Option{paires[i], paires[i+1], paires[i] == choisi})
	}
	return res
}
