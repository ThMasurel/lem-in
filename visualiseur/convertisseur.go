package visualiseur

import (
	"lem-in/analyseur"
	"lem-in/simulateur"
)

// convertirDonnees convertit les données du format interne vers le format JSON
func convertirDonnees(donnees *analyseur.DonneesEntree, tours [][]simulateur.Mouvement, chemins [][]string, distribution []int) DonneesVisualiseur {
	// Convertir les salles
	salles := make([]SalleJSON, len(donnees.Salles))
	for i, salle := range donnees.Salles {
		typeStr := "normal"
		switch salle.Type {
		case analyseur.SalleStart:
			typeStr = "start"
		case analyseur.SalleEnd:
			typeStr = "end"
		}

		salles[i] = SalleJSON{
			Nom:  salle.Nom,
			X:    salle.X,
			Y:    salle.Y,
			Type: typeStr,
		}
	}

	// Convertir les liens
	liens := make([]LienJSON, len(donnees.Liens))
	for i, lien := range donnees.Liens {
		liens[i] = LienJSON{
			Salle1: lien.Salle1,
			Salle2: lien.Salle2,
		}
	}

	return DonneesVisualiseur{
		NbFourmis:    donnees.NbFourmis,
		Salles:       salles,
		Liens:        liens,
		Chemins:      chemins,
		Distribution: distribution,
		Mouvements:   tours,
	}
}
