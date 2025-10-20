package affichage

import (
	"fmt"
	"lem-in/analyseur"
)

// AfficherGrapheAvecLiens affiche le graphe avec les connexions visuelles (facteur x3)
func AfficherGrapheAvecLiens(donnees *analyseur.DonneesEntree) {
	if len(donnees.Salles) == 0 {
		return
	}

	// Trouver les dimensions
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

	// Créer une grille plus grande pour les liens (facteur 3)
	facteur := 3
	largeur := (maxX-minX+1)*facteur + 2
	hauteur := (maxY-minY+1)*facteur + 2

	grille := make([][]rune, hauteur)
	for i := range grille {
		grille[i] = make([]rune, largeur)
		for j := range grille[i] {
			grille[i][j] = ' '
		}
	}

	// Créer une map pour retrouver les positions des salles
	positionsSalles := make(map[string]Point)
	for _, salle := range donnees.Salles {
		x := (salle.X-minX)*facteur + facteur/2
		y := (salle.Y-minY)*facteur + facteur/2
		positionsSalles[salle.Nom] = Point{X: x, Y: y}
	}

	// Dessiner les liens en premier
	for _, lien := range donnees.Liens {
		pos1, existe1 := positionsSalles[lien.Salle1]
		pos2, existe2 := positionsSalles[lien.Salle2]
		if existe1 && existe2 {
			dessinerLien(grille, pos1, pos2)
		}
	}

	// Placer les salles par-dessus les liens
	for _, salle := range donnees.Salles {
		pos := positionsSalles[salle.Nom]
		nomSalle := fmt.Sprintf("[%s]", salle.Nom)

		// Centrer le nom de la salle
		debut := pos.X - len(nomSalle)/2
		for i, char := range nomSalle {
			if debut+i >= 0 && debut+i < largeur {
				grille[pos.Y][debut+i] = char
			}
		}
	}

	// Afficher la grille
	for _, ligne := range grille {
		for _, cellule := range ligne {
			fmt.Printf("%c", cellule)
		}
		fmt.Println()
	}
}