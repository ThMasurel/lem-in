// Package graphe g�re la repr�sentation du graphe de salles
//
// Ce module doit :
// - Cr�er une structure de graphe (liste d'adjacence ou matrice)
// - Ajouter des salles au graphe
// - Ajouter des liens entre les salles
// - R�cup�rer les voisins d'une salle donn�e
// - Identifier la salle de d�part et d'arriv�e
// - V�rifier la validit� du graphe (connectivit� start->end)
//
// Interface principale :
// - NouveauGraphe() -> Graphe
// - AjouterSalle(nom, x, y, type)
// - AjouterLien(salle1, salle2)
// - ObtenirVoisins(salle) -> []string

package graphe

import (
	"fmt"
	"lem-in/analyseur"
)

type Graphe struct {
	Salles    map[string]*analyseur.Salle //Nom -> Salle
	Liens     map[string][]string         //Nom -> liste des voisins
	Start     string                      // Nom de la salle start
	End       string                      // Nom de la salle end
	NbFourmis int                         // Nombre de fourmis

}

func NouveauGraphe(donnees *analyseur.DonneesEntree) *Graphe {
	g := &Graphe{
		Salles:    make(map[string]*analyseur.Salle),
		Liens:     make(map[string][]string),
		NbFourmis: donnees.NbFourmis,
		Start:     donnees.SalleStart,
		End:       donnees.SalleEnd,
	}

	// Remplir les salles (plus de logique Start/End !)
	for _, salle := range donnees.Salles {
		g.Salles[salle.Nom] = &salle
	}

	// Construire les liens
	for _, lien := range donnees.Liens {
		g.Liens[lien.Salle1] = append(g.Liens[lien.Salle1], lien.Salle2)
		g.Liens[lien.Salle2] = append(g.Liens[lien.Salle2], lien.Salle1)
	}

	return g
}

func (g *Graphe) ObtenirVoisins(nomSalle string) []string {

	return g.Liens[nomSalle] // simple
}

// AfficherInfos affiche les informations du graphe pour debug
func (g *Graphe) AfficherInfos() {
	fmt.Printf("=== INFORMATIONS DU GRAPHE ===\n")
	fmt.Printf("Nombre de fourmis: %d\n", g.NbFourmis)
	fmt.Printf("Salle START: %s\n", g.Start)
	fmt.Printf("Salle END: %s\n", g.End)

	fmt.Printf("\nSalles (%d):\n", len(g.Salles))
	for nom, salle := range g.Salles {
		fmt.Printf("  %s: (%d, %d)\n", nom, salle.X, salle.Y)
	}

	fmt.Printf("\nLiens (%d connexions):\n", len(g.Liens))
	for salle, voisins := range g.Liens {
		fmt.Printf("  %s -> %v\n", salle, voisins)
	}
}
