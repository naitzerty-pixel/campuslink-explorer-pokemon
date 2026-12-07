package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"flag"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// pages : tous les templates, chargés une seule fois au démarrage.
var pages = template.Must(template.ParseGlob("templates/*.html"))

// afficher prépare la page en mémoire, puis l'envoie avec le bon code.
// Ainsi, si le template plante, le visiteur ne reçoit pas une page à moitié écrite.
func afficher(w http.ResponseWriter, code int, nom string, donnees map[string]any) {
	var tampon bytes.Buffer
	if err := pages.ExecuteTemplate(&tampon, nom, donnees); err != nil {
		log.Println("template :", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	tampon.WriteTo(w)
}

// pageErreur affiche la page d'erreur avec le code et un message.
func pageErreur(w http.ResponseWriter, code int, message string) {
	afficher(w, code, "erreur.html", map[string]any{
		"Titre":   "Erreur " + strconv.Itoa(code),
		"Code":    code,
		"Message": message,
	})
}

// erreurAPI : 504 si l'API a mis trop de temps, 502 pour toute autre panne.
func erreurAPI(w http.ResponseWriter, err error) {
	log.Println("API :", err)
	if os.IsTimeout(err) {
		pageErreur(w, http.StatusGatewayTimeout, "L'API Pokémon met trop de temps à répondre. Réessaie dans un instant.")
		return
	}
	pageErreur(w, http.StatusBadGateway, "Les données sont indisponibles pour le moment.")
}

// lireID lit un numéro de Pokémon ; false s'il n'est pas valide.
func lireID(texte string) (int, bool) {
	id, err := strconv.Atoi(texte)
	return id, err == nil && id >= 1
}

// accueil affiche la page d'accueil avec quelques chiffres.
func accueil(w http.ResponseWriter, r *http.Request) {
	pokemons, secours, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	total := 0
	for _, p := range pokemons {
		total += p.Total()
	}
	moyenne := 0
	if len(pokemons) > 0 {
		moyenne = total / len(pokemons)
	}
	afficher(w, http.StatusOK, "accueil.html", map[string]any{
		"Titre":       "Accueil",
		"Secours":     secours,
		"Nombre":      len(pokemons),
		"Types":       len(listeTypes(pokemons)),
		"Generations": nbGenerations(pokemons),
		"Moyenne":     moyenne,
	})
}

// catalogue affiche les Pokémon : recherche, filtres, tri et pagination.
func catalogue(w http.ResponseWriter, r *http.Request) {
	pokemons, secours, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	types := listeTypes(pokemons)
	c, err := lireCriteres(r.URL.Query(), types)
	if err != nil {
		pageErreur(w, http.StatusBadRequest, "Paramètre invalide : "+err.Error())
		return
	}

	selection := filtrer(pokemons, c)
	trier(selection, c.Tri)
	morceau, nbPages, err := paginer(selection, c.Page, c.ParPage)
	if err != nil {
		pageErreur(w, http.StatusNotFound, "Cette page du catalogue n'existe pas (il y a "+strconv.Itoa(nbPages)+" page(s)).")
		return
	}

	precedent, suivant := "", ""
	if c.Page > 1 {
		precedent = c.URL(c.Page - 1)
	}
	if c.Page < nbPages {
		suivant = c.URL(c.Page + 1)
	}

	// Les listes déroulantes du formulaire.
	optGen := options(strconv.Itoa(c.Generation), "0", "Toutes")
	for g := 1; g <= 9; g++ {
		optGen = append(optGen, Option{strconv.Itoa(g), "Génération " + strconv.Itoa(g), g == c.Generation})
	}
	optTypes := options(c.Type, "", "Tous")
	for _, t := range types {
		optTypes = append(optTypes, Option{t, t, t == c.Type})
	}
	favoris, _ := lireFavoris()

	afficher(w, http.StatusOK, "catalogue.html", map[string]any{
		"Titre":       "Pokédex",
		"Secours":     secours,
		"C":           c,
		"Total":       len(pokemons),
		"NbResultats": len(selection),
		"Pokemons":    morceau,
		"NbPages":     nbPages,
		"Precedent":   precedent,
		"Suivant":     suivant,
		"CSV":         c.URLCSV(),
		"Favoris":     favoris,
		"Retour":      r.URL.RequestURI(),
		"OptGen":      optGen,
		"OptType":     optTypes,
		"OptSexe":     options(c.Sexe, "", "Tous", "mixte", "Mâle et femelle", "male", "Toujours mâle", "femelle", "Toujours femelle", "asexue", "Asexué"),
		"OptTri":      options(c.Tri, "id", "Numéro", "nom", "Nom (A → Z)", "nom-desc", "Nom (Z → A)", "stats-desc", "Stats (fort → faible)", "stats", "Stats (faible → fort)"),
		"OptParPage":  options(strconv.Itoa(c.ParPage), "10", "10", "20", "20", "30", "30"),
		"Graphique":   graphiqueBarres("Type principal dans la sélection", compterPar(selection, typePrincipal, 6), 0),
	})
}

// exportCSV télécharge toute la sélection filtrée, au format CSV.
func exportCSV(w http.ResponseWriter, r *http.Request) {
	pokemons, _, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	c, err := lireCriteres(r.URL.Query(), listeTypes(pokemons))
	if err != nil {
		pageErreur(w, http.StatusBadRequest, "Paramètre invalide : "+err.Error())
		return
	}
	selection := filtrer(pokemons, c)
	trier(selection, c.Tri)

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="pokemons.csv"`)
	w.Write([]byte{0xEF, 0xBB, 0xBF}) // pour qu'Excel lise bien les accents
	sortie := csv.NewWriter(w)
	sortie.Comma = ';'
	sortie.Write([]string{"numero", "nom", "nom_anglais", "generation", "types", "categorie", "pv", "attaque", "defense", "att_spe", "def_spe", "vitesse", "total"})
	for _, p := range selection {
		s := p.Stats
		sortie.Write([]string{
			strconv.Itoa(p.ID), p.Nom.FR, p.Nom.EN, strconv.Itoa(p.Generation), p.TypesTexte(), p.Categorie,
			strconv.Itoa(s.PV), strconv.Itoa(s.Attaque), strconv.Itoa(s.Defense),
			strconv.Itoa(s.AttSpe), strconv.Itoa(s.DefSpe), strconv.Itoa(s.Vitesse), strconv.Itoa(p.Total()),
		})
	}
	sortie.Flush()
}

// fiche affiche un Pokémon, choisi par son numéro dans l'adresse : /pokemon/25.
func fiche(w http.ResponseWriter, r *http.Request) {
	// 1. Lire le numéro dans l'adresse.
	id, ok := lireID(r.PathValue("id"))
	if !ok {
		pageErreur(w, http.StatusBadRequest, "Paramètre invalide : le numéro du Pokémon doit être un entier positif.")
		return
	}

	// 2. Demander le détail à l'API (route /pokemon/{id}).
	p, err := chargerPokemon(id)
	if errors.Is(err, ErrIntrouvable) {
		pageErreur(w, http.StatusNotFound, "Ce Pokémon n'existe pas.")
		return
	}
	secours := false
	if err != nil {
		// 3. L'API est en panne : on cherche le Pokémon dans la liste déjà en mémoire.
		log.Println("API (détail) :", err)
		pokemons, _, errListe := collection()
		trouve := false
		if errListe == nil {
			p, trouve = trouver(pokemons, id)
		}
		if !trouve {
			erreurAPI(w, err)
			return
		}
		secours = true
	}
	afficher(w, http.StatusOK, "fiche.html", donneesFiche(p, secours, p.Nom.FR))
}

// decouverte affiche un Pokémon tiré au hasard.
func decouverte(w http.ResponseWriter, r *http.Request) {
	pokemons, secours, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	if len(pokemons) == 0 {
		pageErreur(w, http.StatusBadGateway, "Aucun Pokémon disponible.")
		return
	}
	p := pokemons[rand.Intn(len(pokemons))]
	w.Header().Set("Cache-Control", "no-store") // un nouveau tirage à chaque visite
	donnees := donneesFiche(p, secours, "Découverte")
	donnees["Decouverte"] = true
	afficher(w, http.StatusOK, "fiche.html", donnees)
}

// donneesFiche prépare tout ce qu'affiche la fiche d'un Pokémon.
func donneesFiche(p Pokemon, secours bool, titre string) map[string]any {
	donnees := map[string]any{
		"Titre":   titre,
		"Secours": secours,
		"P":       p,
		"Stats":   graphiqueBarres("Statistiques de base", statsDe(p), 255), // 255 : la stat la plus haute possible
		"Retour":  "/pokemon/" + strconv.Itoa(p.ID),
	}

	// Routes /types et /types/{id} : combien de Pokémon partagent le type principal.
	if len(p.Types) > 0 && !secours {
		types, err := listeTypesAPI()
		if err != nil {
			log.Println("API (types) :", err)
		}
		for _, t := range types {
			if t.Nom.FR == p.Types[0].Nom {
				if detail, err := chargerType(t.ID); err == nil {
					donnees["TypeNom"] = detail.Nom.FR
					donnees["TypeNombre"] = len(detail.Pokemons)
				} else {
					log.Println("API (type) :", err)
				}
			}
		}
	}

	favoris, _ := lireFavoris()
	donnees["Favori"] = favoris[p.ID]
	return donnees
}

// comparer affiche deux Pokémon côte à côte : /comparer?a=1&b=4.
func comparer(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	donnees := map[string]any{"Titre": "Comparer", "ValA": q.Get("a"), "ValB": q.Get("b")}
	if q.Get("a") == "" && q.Get("b") == "" {
		afficher(w, http.StatusOK, "comparer.html", donnees) // juste le formulaire
		return
	}
	a, okA := lireID(q.Get("a"))
	b, okB := lireID(q.Get("b"))
	if !okA || !okB {
		pageErreur(w, http.StatusBadRequest, "Paramètre invalide : a et b doivent être deux numéros de Pokémon.")
		return
	}
	pokemons, secours, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	pa, trouveA := trouver(pokemons, a)
	pb, trouveB := trouver(pokemons, b)
	if !trouveA || !trouveB {
		pageErreur(w, http.StatusNotFound, "Au moins un des deux Pokémon n'existe pas.")
		return
	}
	donnees["Secours"] = secours
	donnees["A"] = pa
	donnees["B"] = pb
	afficher(w, http.StatusOK, "comparer.html", donnees)
}

// statistiques : une courbe et deux graphiques en barres.
func statistiques(w http.ResponseWriter, r *http.Request) {
	pokemons, secours, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	moyennes := moyenneParGeneration(pokemons)
	libelles := []string{}
	for i := range moyennes {
		libelles = append(libelles, "Génération "+strconv.Itoa(i+1))
	}
	generation := func(p Pokemon) string { return "Génération " + strconv.Itoa(p.Generation) }
	afficher(w, http.StatusOK, "statistiques.html", map[string]any{
		"Titre":       "Statistiques",
		"Secours":     secours,
		"Courbe":      graphiqueCourbe("Total des stats moyen, par génération", libelles, moyennes, 350),
		"Types":       graphiqueBarres("Pokémon par type principal", compterPar(pokemons, typePrincipal, 0), 0),
		"Generations": graphiqueBarres("Pokémon par génération", compterPar(pokemons, generation, 0), 0),
	})
}

// favoris affiche la liste commune des favoris.
func favoris(w http.ResponseWriter, r *http.Request) {
	pokemons, secours, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	ids, err := lireFavoris()
	if err != nil {
		log.Println("favoris :", err)
	}
	liste := []Pokemon{}
	for _, p := range pokemons {
		if ids[p.ID] {
			liste = append(liste, p)
		}
	}
	afficher(w, http.StatusOK, "favoris.html", map[string]any{
		"Titre":    "Favoris",
		"Secours":  secours,
		"Pokemons": liste,
	})
}

// modifierFavoris ajoute ou retire un favori (formulaire POST), puis revient à la page d'origine.
func modifierFavoris(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		pageErreur(w, http.StatusBadRequest, "Formulaire invalide.")
		return
	}
	id, ok := lireID(r.PostForm.Get("id"))
	action := r.PostForm.Get("action")
	if !ok || (action != "ajouter" && action != "retirer") {
		pageErreur(w, http.StatusBadRequest, "Paramètre invalide.")
		return
	}
	pokemons, _, err := collection()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	if _, trouve := trouver(pokemons, id); !trouve {
		pageErreur(w, http.StatusNotFound, "Ce Pokémon n'existe pas.")
		return
	}
	if err := modifierFavori(id, action == "ajouter"); err != nil {
		log.Println("favoris :", err)
		pageErreur(w, http.StatusInternalServerError, "Impossible d'enregistrer les favoris.")
		return
	}

	// On ne revient que sur une page de notre site (une adresse qui commence par un seul « / »).
	retour := r.PostForm.Get("retour")
	if !strings.HasPrefix(retour, "/") || strings.HasPrefix(retour, "//") {
		retour = "/favoris"
	}
	http.Redirect(w, r, retour, http.StatusSeeOther)
}

// apropos affiche la page « À propos ».
func apropos(w http.ResponseWriter, r *http.Request) {
	afficher(w, http.StatusOK, "apropos.html", map[string]any{"Titre": "À propos"})
}

func main() {
	adresse := flag.String("adresse", "localhost:8080", "adresse d'écoute du serveur")
	flag.StringVar(&apiBase, "api", apiBase, "adresse de l'API (pour simuler une panne)")
	delai := flag.Duration("delai", 10*time.Second, "délai maximal de chaque appel à l'API")
	sansSecours := flag.Bool("sans-secours", false, "désactive la copie de secours (pour montrer 502 et 504)")
	flag.Parse()
	client.Timeout = *delai
	secoursActif = !*sansSecours

	mux := http.NewServeMux()

	// les fichiers CSS et images du dossier static
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// les pages
	mux.HandleFunc("GET /{$}", accueil)
	mux.HandleFunc("GET /catalogue", catalogue)
	mux.HandleFunc("GET /catalogue.csv", exportCSV)
	mux.HandleFunc("GET /pokemon/{id}", fiche)
	mux.HandleFunc("GET /decouverte", decouverte)
	mux.HandleFunc("GET /comparer", comparer)
	mux.HandleFunc("GET /statistiques", statistiques)
	mux.HandleFunc("GET /favoris", favoris)
	mux.HandleFunc("POST /favoris", modifierFavoris)
	mux.HandleFunc("GET /a-propos", apropos)

	// toutes les autres adresses : page 404
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		pageErreur(w, http.StatusNotFound, "Page introuvable.")
	})

	log.Println("Serveur lancé sur http://" + *adresse)
	log.Fatal(http.ListenAndServe(*adresse, mux))
}
