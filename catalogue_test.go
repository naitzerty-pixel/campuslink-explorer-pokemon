package main

import (
	"net/url"
	"testing"
)

// Quelques Pokémon écrits à la main pour les tests (pas besoin de l'API).
var exemple = []Pokemon{
	{ID: 1, Nom: Nom{FR: "Bulbizarre", EN: "Bulbasaur"}, Categorie: "Pokémon Graine", Generation: 1,
		Types: []Type{{Nom: "Plante"}, {Nom: "Poison"}}, Stats: Stats{45, 49, 49, 65, 65, 45}, Sexe: &Sexe{87.5, 12.5}},
	{ID: 4, Nom: Nom{FR: "Salamèche", EN: "Charmander"}, Categorie: "Pokémon Lézard", Generation: 1,
		Types: []Type{{Nom: "Feu"}}, Stats: Stats{39, 52, 43, 60, 50, 65}, Sexe: &Sexe{87.5, 12.5}},
	{ID: 25, Nom: Nom{FR: "Pikachu", EN: "Pikachu"}, Categorie: "Pokémon Souris", Generation: 1,
		Types: []Type{{Nom: "Électrik"}}, Stats: Stats{35, 55, 40, 50, 50, 90}, Sexe: &Sexe{50, 50}},
	{ID: 81, Nom: Nom{FR: "Magnéti", EN: "Magnemite"}, Categorie: "Pokémon Magnétique", Generation: 1,
		Types: []Type{{Nom: "Électrik"}, {Nom: "Acier"}}, Stats: Stats{25, 35, 70, 95, 55, 45}, Sexe: nil},
	{ID: 150, Nom: Nom{FR: "Mewtwo", EN: "Mewtwo"}, Categorie: "Pokémon Génétique", Generation: 1,
		Types: []Type{{Nom: "Psy"}}, Stats: Stats{106, 110, 90, 154, 90, 130}, Sexe: nil},
	{ID: 172, Nom: Nom{FR: "Pichu", EN: "Pichu"}, Categorie: "Pokémon Minisouris", Generation: 2,
		Types: []Type{{Nom: "Électrik"}}, Stats: Stats{20, 40, 15, 35, 35, 60}, Sexe: &Sexe{50, 50}},
}

// ids renvoie les numéros d'une liste, pour comparer facilement.
func ids(liste []Pokemon) []int {
	res := []int{}
	for _, p := range liste {
		res = append(res, p.ID)
	}
	return res
}

func memes(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTotal(t *testing.T) {
	if exemple[2].Total() != 320 {
		t.Errorf("total de Pikachu : obtenu %d, attendu 320", exemple[2].Total())
	}
}

// La recherche ignore les majuscules et regarde le nom français, anglais et la catégorie.
func TestRecherche(t *testing.T) {
	cas := []struct {
		q       string
		attendu []int
	}{
		{"PIKA", []int{25}},
		{"charmander", []int{4}},   // nom anglais
		{"souris", []int{25, 172}}, // catégorie
		{"personne", []int{}},      // aucun résultat
	}
	for _, c := range cas {
		res := filtrer(exemple, Criteres{Recherche: c.q, StatMin: -1, StatMax: -1})
		if !memes(ids(res), c.attendu) {
			t.Errorf("recherche %q : obtenu %v, attendu %v", c.q, ids(res), c.attendu)
		}
	}
}

// Les filtres se combinent entre eux.
func TestFiltresCombines(t *testing.T) {
	c := Criteres{Type: "Électrik", Generation: 1, StatMin: -1, StatMax: -1}
	if res := ids(filtrer(exemple, c)); !memes(res, []int{25, 81}) {
		t.Errorf("Électrik de génération 1 : obtenu %v", res)
	}
	c = Criteres{Sexe: "asexue", StatMin: 500, StatMax: -1}
	if res := ids(filtrer(exemple, c)); !memes(res, []int{150}) {
		t.Errorf("asexués avec 500 de stats ou plus : obtenu %v", res)
	}
	c = Criteres{Type: "Électrik", StatMin: 300, StatMax: 330}
	if res := ids(filtrer(exemple, c)); !memes(res, []int{25, 81}) {
		t.Errorf("Électrik entre 300 et 330 : obtenu %v", res)
	}
}

// Le tri par nom et par stats ; à égalité, par numéro.
func TestTri(t *testing.T) {
	liste := append([]Pokemon{}, exemple...)
	trier(liste, "nom")
	if res := ids(liste); !memes(res, []int{1, 81, 150, 172, 25, 4}) {
		t.Errorf("tri par nom : obtenu %v", res)
	}
	trier(liste, "stats-desc")
	if res := ids(liste); !memes(res, []int{150, 81, 25, 1, 4, 172}) {
		t.Errorf("tri par stats décroissant : obtenu %v", res)
	}
}

// La pagination découpe bien, et une page trop loin est refusée.
func TestPagination(t *testing.T) {
	morceau, nbPages, err := paginer(exemple, 2, 4)
	if err != nil || nbPages != 2 || !memes(ids(morceau), []int{150, 172}) {
		t.Errorf("page 2 par 4 : obtenu %v, %d pages, err %v", ids(morceau), nbPages, err)
	}
	if _, _, err := paginer(exemple, 3, 4); err != ErrPageInconnue {
		t.Errorf("page 3 sur 2 : une erreur était attendue")
	}
	if morceau, nbPages, err := paginer(nil, 1, 10); err != nil || nbPages != 1 || len(morceau) != 0 {
		t.Errorf("liste vide : la page 1 doit exister et être vide")
	}
}

// Les liens « précédent » et « suivant » gardent la recherche, les filtres et le tri.
func TestLiensGardentLesCriteres(t *testing.T) {
	v := url.Values{"q": {"pika"}, "gen": {"1"}, "statmin": {"300"}, "tri": {"nom"}, "parpage": {"10"}}
	c, err := lireCriteres(v, nil)
	if err != nil {
		t.Fatal(err)
	}
	lien, _ := url.Parse(c.URL(2))
	q := lien.Query()
	if q.Get("q") != "pika" || q.Get("gen") != "1" || q.Get("statmin") != "300" ||
		q.Get("tri") != "nom" || q.Get("parpage") != "10" || q.Get("page") != "2" {
		t.Errorf("le lien de la page 2 perd des critères : %s", c.URL(2))
	}
}

// Les paramètres invalides sont refusés (le serveur répondra 400).
func TestParametresInvalides(t *testing.T) {
	types := []string{"Feu", "Eau"}
	invalides := []url.Values{
		{"parpage": {"15"}},
		{"page": {"0"}},
		{"page": {"abc"}},
		{"gen": {"10"}},
		{"statmin": {"-3"}},
		{"statmin": {"500"}, "statmax": {"200"}},
		{"sexe": {"robot"}},
		{"tri": {"prix"}},
		{"type": {"Lumière"}},
	}
	for _, v := range invalides {
		if _, err := lireCriteres(v, types); err == nil {
			t.Errorf("%v aurait dû être refusé", v)
		}
	}
	if _, err := lireCriteres(url.Values{"type": {"Feu"}, "gen": {"3"}, "sexe": {"asexue"}}, types); err != nil {
		t.Errorf("paramètres valides refusés : %v", err)
	}
}

func TestSexe(t *testing.T) {
	if exemple[3].CleSexe() != "asexue" || exemple[2].CleSexe() != "mixte" {
		t.Errorf("Magnéti doit être asexué et Pikachu mixte")
	}
	if (Pokemon{Sexe: &Sexe{100, 0}}).CleSexe() != "male" {
		t.Errorf("100 %% mâle doit donner « male »")
	}
}

func TestResistanceTexte(t *testing.T) {
	if (Resistance{Multiplicateur: 0.5}).Texte() != "×0,5" || (Resistance{Multiplicateur: 2}).Texte() != "×2" {
		t.Errorf("les multiplicateurs doivent s'écrire ×0,5 et ×2")
	}
}
