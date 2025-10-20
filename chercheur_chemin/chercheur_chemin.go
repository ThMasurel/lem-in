// Package chercheur_chemin implémente les algorithmes de recherche de chemins
//
// Ce module doit :
// - Implémenter BFS (Breadth-First Search) pour trouver le chemin le plus court
// - Implémenter DFS (Depth-First Search) comme alternative
// - Trouver tous les chemins possibles entre start et end
// - Sélectionner les meilleurs chemins (les plus courts)
// - Gérer les chemins multiples pour optimiser le flux de fourmis
//
// Interface principale :
// - TrouverChemin(graphe, debut, fin) -> []Chemin
// - TrouverTousLesChemins(graphe, debut, fin) -> [][]string
// - CheminLePlusCourt(graphe, debut, fin) -> []string

package chercheur_chemin

import (
	"lem-in/analyseur"
	"lem-in/graphe"
)

func TrouverCheminLePlusCourt(g *graphe.Graphe) []string {

	if g.Start == g.End {
		return []string{g.Start}
	}

	queue := []string{g.Start}

	// map des salles visités
	visite := make(map[string]bool)
	visite[g.Start] = true

	// Map des précédents pour file d'ariane
	precedent := make(map[string]string)
	precedent[g.Start] = ""

	// boucle principale
	for len(queue) > 0 {
		salleActuelle := queue[0]
		queue = queue[1:]

		// si end atteind, chemin trouvé
		if salleActuelle == g.End {
			return reconstruireChemin(precedent, g.End)
		}

		// Explorer les voisins de la salles acutelle
		for _, voisin := range g.ObtenirVoisins(salleActuelle) {
			// si le voisin n'as pas été vérifié
			if !visite[voisin] {
				visite[voisin] = true             // marquer comme visité
				precedent[voisin] = salleActuelle // enregistré d'ou l'on vient pour fil d'ariane
				queue = append(queue, voisin)     // ajouter à la queue
			}
		}
	}
	// aucun chemin trouvé
	return nil

}

// reconstruire le chemin depuis les maps précédentes

func reconstruireChemin(precedent map[string]string, fin string) []string {
	chemin := []string{}
	actuel := fin

	//remonte au début
	for actuel != "" {
		chemin = append([]string{actuel}, chemin...)
		actuel = precedent[actuel]
	}
	return chemin
}

// TrouverCheminsDisjoints trouve plusieurs chemins disjoints (sans salles communes sauf start/end)
func TrouverCheminsDisjoints(g *graphe.Graphe) [][]string {
	// Pour les petits graphes, utiliser l'algorithme exhaustif
	if len(g.Salles) <= 15 {
		return trouverCheminsExhaustif(g)
	}
	
	// Pour les grands graphes, utiliser l'algorithme greedy amélioré
	return trouverCheminsGreedy(g)
}

// trouverCheminsExhaustif utilise la méthode exhaustive pour les petits graphes
func trouverCheminsExhaustif(g *graphe.Graphe) [][]string {
	// Étape 1: Trouver tous les chemins possibles
	tousLesChemins := trouverTousLesChemins(g)
	
	// Étape 2: Trouver la meilleure combinaison disjointe
	meilleureCombinaison := trouverMeilleureCombinaison(tousLesChemins)
	
	return meilleureCombinaison
}

// trouverCheminsGreedy utilise l'ancien algorithme greedy amélioré
func trouverCheminsGreedy(g *graphe.Graphe) [][]string {
	var chemins [][]string

	// Copier le graphe pour pouvoir le modifier
	grapheModifie := copierGraphe(g)

	// Chercher des chemins jusqu'à ce qu'il n'y en ait plus
	for {
		chemin := TrouverCheminLePlusCourt(grapheModifie)
		if chemin == nil || len(chemin) <= 1 {
			break
		}

		chemins = append(chemins, chemin)

		// Si le chemin est direct (start -> end), supprimer la connexion directe
		// pour forcer la recherche d'autres chemins plus longs
		if len(chemin) == 2 {
			supprimerLienDirect(grapheModifie, chemin[0], chemin[1])
		} else {
			// Retirer les nœuds intermédiaires du chemin (pas start ni end)
			for i := 1; i < len(chemin)-1; i++ {
				supprimerSalleDeGraphe(grapheModifie, chemin[i])
			}
		}
	}

	return chemins
}

// trouverTousLesChemins trouve tous les chemins possibles entre start et end
func trouverTousLesChemins(g *graphe.Graphe) [][]string {
	var tousLesChemins [][]string
	visite := make(map[string]bool)
	cheminActuel := []string{g.Start}
	
	trouverCheminsRecursif(g, g.Start, g.End, cheminActuel, visite, &tousLesChemins)
	
	return tousLesChemins
}

// trouverCheminsRecursif trouve récursivement tous les chemins
func trouverCheminsRecursif(g *graphe.Graphe, actuel, fin string, cheminActuel []string, visite map[string]bool, resultats *[][]string) {
	if actuel == fin {
		// Copier le chemin trouvé
		nouveauChemin := make([]string, len(cheminActuel))
		copy(nouveauChemin, cheminActuel)
		*resultats = append(*resultats, nouveauChemin)
		return
	}
	
	visite[actuel] = true
	
	for _, voisin := range g.ObtenirVoisins(actuel) {
		if !visite[voisin] {
			cheminActuel = append(cheminActuel, voisin)
			trouverCheminsRecursif(g, voisin, fin, cheminActuel, visite, resultats)
			cheminActuel = cheminActuel[:len(cheminActuel)-1]
		}
	}
	
	visite[actuel] = false
}

// trouverMeilleureCombinaison trouve la meilleure combinaison de chemins disjoints
func trouverMeilleureCombinaison(chemins [][]string) [][]string {
	if len(chemins) == 0 {
		return nil
	}
	
	var meilleureCombinaison [][]string
	maxChemins := 0
	
	// Trier les chemins par longueur (plus courts d'abord)
	triParLongueur(chemins)
	
	// Tester toutes les combinaisons possibles
	for i := 0; i < (1 << len(chemins)); i++ {
		combinaison := [][]string{}
		
		for j := 0; j < len(chemins); j++ {
			if (i & (1 << j)) != 0 {
				combinaison = append(combinaison, chemins[j])
			}
		}
		
		if sontDisjoints(combinaison) && len(combinaison) > maxChemins {
			maxChemins = len(combinaison)
			meilleureCombinaison = combinaison
		}
	}
	
	return meilleureCombinaison
}

// sontDisjoints vérifie si une liste de chemins sont disjoints
func sontDisjoints(chemins [][]string) bool {
	sallesUtilisees := make(map[string]bool)
	
	for _, chemin := range chemins {
		// Vérifier les salles intermédiaires (pas start ni end)
		for i := 1; i < len(chemin)-1; i++ {
			salle := chemin[i]
			if sallesUtilisees[salle] {
				return false
			}
			sallesUtilisees[salle] = true
		}
	}
	
	return true
}

// triParLongueur trie les chemins par longueur croissante
func triParLongueur(chemins [][]string) {
	for i := 0; i < len(chemins)-1; i++ {
		for j := i + 1; j < len(chemins); j++ {
			if len(chemins[i]) > len(chemins[j]) {
				chemins[i], chemins[j] = chemins[j], chemins[i]
			}
		}
	}
}

// copierGraphe crée une copie profonde du graphe
func copierGraphe(g *graphe.Graphe) *graphe.Graphe {
	nouveau := &graphe.Graphe{
		Salles:    make(map[string]*analyseur.Salle),
		Liens:     make(map[string][]string),
		Start:     g.Start,
		End:       g.End,
		NbFourmis: g.NbFourmis,
	}

	// Copier les salles
	for nom, salle := range g.Salles {
		nouvelleSalle := *salle // copie de la valeur
		nouveau.Salles[nom] = &nouvelleSalle
	}

	// Copier les liens
	for salle, voisins := range g.Liens {
		nouveau.Liens[salle] = make([]string, len(voisins))
		copy(nouveau.Liens[salle], voisins)
	}

	return nouveau
}

// supprimerSalleDeGraphe retire une salle et tous ses liens du graphe
func supprimerSalleDeGraphe(g *graphe.Graphe, nomSalle string) {
	// Supprimer la salle
	delete(g.Salles, nomSalle)

	// Supprimer tous les liens vers cette salle
	for salle, voisins := range g.Liens {
		nouveauxVoisins := []string{}
		for _, voisin := range voisins {
			if voisin != nomSalle {
				nouveauxVoisins = append(nouveauxVoisins, voisin)
			}
		}
		g.Liens[salle] = nouveauxVoisins
	}

	// Supprimer les liens de cette salle
	delete(g.Liens, nomSalle)
}

// ChoisirMeilleureCombinaison sélectionne la combinaison de chemins qui minimise le nombre de tours
func ChoisirMeilleureCombinaison(chemins [][]string, nbFourmis int) [][]string {
	if len(chemins) == 0 {
		return nil
	}

	meilleurTemps := calculerTempsTotal(chemins[:1], nbFourmis)
	meilleureCombinaisonTaille := 1

	// Tester différentes combinaisons de chemins
	for i := 1; i <= len(chemins); i++ {
		temps := calculerTempsTotal(chemins[:i], nbFourmis)
		if temps < meilleurTemps {
			meilleurTemps = temps
			meilleureCombinaisonTaille = i
		}
	}

	return chemins[:meilleureCombinaisonTaille]
}

// calculerTempsTotal calcule le nombre de tours nécessaires pour faire passer toutes les fourmis
func calculerTempsTotal(chemins [][]string, nbFourmis int) int {
	if len(chemins) == 0 {
		return nbFourmis * 1000 // Temps infini si pas de chemin
	}

	// Distribution optimale des fourmis sur les chemins
	distribution := DistribuerFourmis(chemins, nbFourmis)

	tempsMax := 0
	for i, chemin := range chemins {
		if distribution[i] > 0 {
			// Temps = (longueur du chemin - 1) + nombre de fourmis sur ce chemin - 1
			temps := (len(chemin) - 1) + distribution[i] - 1
			if temps > tempsMax {
				tempsMax = temps
			}
		}
	}

	return tempsMax
}

// DistribuerFourmis distribue les fourmis de manière optimale sur les chemins disponibles
func DistribuerFourmis(chemins [][]string, nbFourmis int) []int {
	distribution := make([]int, len(chemins))

	if len(chemins) == 0 {
		return distribution
	}

	// Stratégie simple : distribuer de manière équitable en tenant compte de la longueur des chemins
	fourmisRestantes := nbFourmis

	for fourmisRestantes > 0 {
		// Trouver le chemin qui bénéficierait le plus d'une fourmi supplémentaire
		meilleurChemin := 0
		meilleurGain := -1

		for i := range chemins {
			// Calculer le temps actuel de ce chemin
			tempsActuel := (len(chemins[i]) - 1) + distribution[i] - 1
			if distribution[i] == 0 {
				tempsActuel = len(chemins[i]) - 1
			}

			// Priorité aux chemins les plus courts et moins chargés
			gain := 1000 - tempsActuel - distribution[i]

			if gain > meilleurGain {
				meilleurGain = gain
				meilleurChemin = i
			}
		}

		distribution[meilleurChemin]++
		fourmisRestantes--
	}

	return distribution
}

// supprimerLienDirect retire un lien spécifique entre deux salles
func supprimerLienDirect(g *graphe.Graphe, salle1, salle2 string) {
	// Supprimer salle2 des voisins de salle1
	if voisins, existe := g.Liens[salle1]; existe {
		nouveauxVoisins := []string{}
		for _, voisin := range voisins {
			if voisin != salle2 {
				nouveauxVoisins = append(nouveauxVoisins, voisin)
			}
		}
		g.Liens[salle1] = nouveauxVoisins
	}

	// Supprimer salle1 des voisins de salle2
	if voisins, existe := g.Liens[salle2]; existe {
		nouveauxVoisins := []string{}
		for _, voisin := range voisins {
			if voisin != salle1 {
				nouveauxVoisins = append(nouveauxVoisins, voisin)
			}
		}
		g.Liens[salle2] = nouveauxVoisins
	}
}
