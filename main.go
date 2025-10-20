package main

import (
	"fmt"
	"lem-in/affichage"
	"lem-in/analyseur"
	"lem-in/chercheur_chemin"
	"lem-in/graphe"
	"lem-in/simulateur"
	"lem-in/sortie"
	"lem-in/visualiseur"
	"os"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("Usage: go run main.go <examples/filename.txt> [--standard|--visualize]")
		return
	}

	filename := os.Args[1]
	standardMode := len(os.Args) == 3 && os.Args[2] == "--standard"
	visualizeMode := len(os.Args) == 3 && os.Args[2] == "--visualize"

	// Utiliser l'analyseur pour parser le fichier
	donnees, err := analyseur.AnalyserEntree(filename)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// Créer le graphe
	g := graphe.NouveauGraphe(donnees)

	// Trouver les chemins disjoints optimaux
	cheminsDisjoints := chercheur_chemin.TrouverCheminsDisjoints(g)
	if len(cheminsDisjoints) == 0 {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// Choisir la meilleure combinaison de chemins
	meilleursChemins := chercheur_chemin.ChoisirMeilleureCombinaison(cheminsDisjoints, g.NbFourmis)
	
	// Obtenir la distribution optimale des fourmis
	distribution := chercheur_chemin.DistribuerFourmis(meilleursChemins, g.NbFourmis)
	
	// Simuler les mouvements des fourmis
	tours := simulateur.SimulerMouvements(meilleursChemins, g.NbFourmis, distribution)

	// Afficher le résultat selon les spécifications lem-in
	if visualizeMode {
		// Mode visualisation HTML
		err = visualiseur.GenererVisualisationHTML(donnees, tours, meilleursChemins, distribution)
		if err != nil {
			fmt.Printf("Erreur lors de la génération de la visualisation: %v\n", err)
			return
		}
	} else if standardMode {
		sortie.AfficherResultat(donnees, tours, filename)
	} else {
		sortie.AfficherResultatPretty(donnees, tours, filename, meilleursChemins, distribution)

		// Afficher le schéma graphique pour visualisation (seulement en mode pretty)
		fmt.Println("\nReprésentation avec les liens:")
		affichage.AfficherGrapheAvecLiens(donnees)
	}
}
