package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Compte : un libellé et la valeur qui va avec.
type Compte struct {
	Libelle string
	Valeur  int
}

// compterPar compte les Pokémon selon une propriété (type, génération...).
// Au-delà de max libellés, le reste est regroupé dans « Autres » (0 : pas de limite).
func compterPar(liste []Pokemon, cle func(Pokemon) string, max int) []Compte {
	n := map[string]int{}
	for _, p := range liste {
		n[cle(p)]++
	}
	comptes := []Compte{}
	for libelle, valeur := range n {
		comptes = append(comptes, Compte{libelle, valeur})
	}
	// Du plus grand au plus petit ; à égalité, par ordre alphabétique.
	sort.Slice(comptes, func(i, j int) bool {
		if comptes[i].Valeur != comptes[j].Valeur {
			return comptes[i].Valeur > comptes[j].Valeur
		}
		return comptes[i].Libelle < comptes[j].Libelle
	})
	if max > 0 && len(comptes) > max {
		autres := 0
		for _, c := range comptes[max:] {
			autres += c.Valeur
		}
		comptes = append(comptes[:max], Compte{"Autres", autres})
	}
	return comptes
}

// typePrincipal : le premier type du Pokémon (pour les graphiques).
func typePrincipal(p Pokemon) string {
	if len(p.Types) == 0 {
		return "Inconnu"
	}
	return p.Types[0].Nom
}

// statsDe : les six statistiques d'un Pokémon, prêtes pour un graphique en barres.
func statsDe(p Pokemon) []Compte {
	s := p.Stats
	return []Compte{
		{"PV", s.PV}, {"Attaque", s.Attaque}, {"Défense", s.Defense},
		{"Attaque spéciale", s.AttSpe}, {"Défense spéciale", s.DefSpe}, {"Vitesse", s.Vitesse},
	}
}

// Barre : une barre du graphique, avec ses positions en pixels.
type Barre struct {
	Libelle string
	Valeur  int
	Y       int
	YTexte  int
	Largeur int
	XValeur int
}

// GraphBarres : un graphique en barres horizontales, dessiné en SVG.
type GraphBarres struct {
	Titre   string
	Largeur int
	Hauteur int
	Barres  []Barre
}

// graphiqueBarres calcule la position et la longueur de chaque barre.
// Les libellés sont à gauche (jusqu'à x = 160), les barres partent de x = 170
// et la plus grande mesure 320 pixels. Chaque ligne fait 30 pixels de haut.
// maxi : la valeur qui remplit toute la barre (0 : la plus grande valeur de la liste).
func graphiqueBarres(titre string, comptes []Compte, maxi int) GraphBarres {
	g := GraphBarres{Titre: titre, Largeur: 550, Hauteur: len(comptes)*30 + 10}
	if maxi == 0 {
		for _, c := range comptes {
			maxi = max(maxi, c.Valeur)
		}
	}
	for i, c := range comptes {
		largeur := 0
		if maxi > 0 {
			largeur = min(c.Valeur*320/maxi, 320)
		}
		y := 5 + i*30
		g.Barres = append(g.Barres, Barre{
			Libelle: c.Libelle,
			Valeur:  c.Valeur,
			Y:       y,
			YTexte:  y + 15,
			Largeur: largeur,
			XValeur: 170 + largeur + 6,
		})
	}
	return g
}

// Point : un point de la courbe.
type Point struct {
	X, Y    int
	Valeur  int
	Libelle string
}

// Repere : une graduation sur un axe.
type Repere struct {
	X, Y  int
	Texte string
}

// GraphCourbe : une courbe, dessinée en SVG.
type GraphCourbe struct {
	Titre                     string
	Largeur, Hauteur          int
	Gauche, Droite, Haut, Bas int    // les bords de la zone de dessin
	Trace                     string // les points au format SVG : "x,y x,y ..."
	Points                    []Point
	ReperesX, ReperesY        []Repere
}

// graphiqueCourbe calcule les points d'une courbe (un point par valeur).
// L'axe vertical va de minAxe à la plus grande valeur.
func graphiqueCourbe(titre string, libelles []string, valeurs []int, minAxe int) GraphCourbe {
	g := GraphCourbe{Titre: titre, Largeur: 640, Hauteur: 280, Gauche: 45, Droite: 610, Haut: 15, Bas: 245}
	n := len(valeurs)
	if n == 0 {
		return g
	}
	maxi := minAxe + 1
	for _, v := range valeurs {
		maxi = max(maxi, v)
	}
	// hauteur : transforme une valeur en position verticale (en SVG, y grandit vers le bas).
	hauteur := func(v int) int {
		return g.Bas - (v-minAxe)*(g.Bas-g.Haut)/(maxi-minAxe)
	}
	pas := 0
	if n > 1 {
		pas = (g.Droite - g.Gauche) / (n - 1)
	}
	trace := []string{}
	for i, v := range valeurs {
		x := g.Gauche + i*pas
		y := hauteur(v)
		trace = append(trace, fmt.Sprintf("%d,%d", x, y))
		g.Points = append(g.Points, Point{X: x, Y: y, Valeur: v, Libelle: libelles[i]})
		g.ReperesX = append(g.ReperesX, Repere{X: x, Y: g.Bas + 18, Texte: strconv.Itoa(i + 1)})
	}
	g.Trace = strings.Join(trace, " ")
	for _, v := range []int{minAxe, (minAxe + maxi) / 2, maxi} {
		g.ReperesY = append(g.ReperesY, Repere{X: g.Gauche - 8, Y: hauteur(v) + 4, Texte: strconv.Itoa(v)})
	}
	return g
}

// moyenneParGeneration : la moyenne du total des stats, génération par génération.
func moyenneParGeneration(liste []Pokemon) []int {
	n := nbGenerations(liste)
	sommes := make([]int, n)
	nombres := make([]int, n)
	for _, p := range liste {
		if p.Generation >= 1 {
			sommes[p.Generation-1] += p.Total()
			nombres[p.Generation-1]++
		}
	}
	moyennes := make([]int, n)
	for i := range moyennes {
		if nombres[i] > 0 {
			moyennes[i] = sommes[i] / nombres[i]
		}
	}
	return moyennes
}
