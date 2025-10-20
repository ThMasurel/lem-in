package affichage

import (
	"fmt"
	"lem-in/analyseur"
)

// Point représente une coordonnée X,Y
type Point struct {
	X, Y int
}

// AfficherVisualisationSalles affiche une grille simple des salles
func AfficherVisualisationSalles(donnees *analyseur.DonneesEntree) {
	if len(donnees.Salles) == 0 {
		return
	}

	// Trouver les dimensions minimales et maximales
	minX, maxX := donnees.Salles[0].X, donnees.Salles[0].X
	minY, maxY := donnees.Salles[0].Y, donnees.Salles[0].Y

	for _, salle := range donnees.Salles {
		if salle.X < minX {
			minX = salle.X
		}
		if salle.X > maxX {
			maxX = salle.X
		}
		if salle.Y < minY {
			minY = salle.Y
		}
		if salle.Y > maxY {
			maxY = salle.Y
		}
	}

	// Forcer l'affichage depuis X=0 et Y=0
	if minX > 0 {
		minX = 0
	}
	if minY > 0 {
		minY = 0
	}

	// Créer une grille pour l'affichage
	largeur := maxX - minX + 1
	hauteur := maxY - minY + 1

	// Créer une map pour associer les positions aux salles
	grille := make([][]string, hauteur)
	for i := range grille {
		grille[i] = make([]string, largeur)
		for j := range grille[i] {
			grille[i][j] = "."
		}
	}

	// Placer les salles dans la grille
	for _, salle := range donnees.Salles {
		x := salle.X - minX
		y := salle.Y - minY

		// Utiliser Y directement (sans inversion)
		yAffichage := y

		// Formatter selon le type de salle
		switch salle.Type {
		case analyseur.SalleStart:
			grille[yAffichage][x] = fmt.Sprintf("%s", salle.Nom)
		case analyseur.SalleEnd:
			grille[yAffichage][x] = fmt.Sprintf("%s", salle.Nom)
		default:
			grille[yAffichage][x] = fmt.Sprintf("%s", salle.Nom)
		}
	}

	// Afficher la grille
	for _, ligne := range grille {
		for _, cellule := range ligne {
			fmt.Print(cellule)
		}
		fmt.Println()
	}
}