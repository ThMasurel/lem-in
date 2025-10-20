package visualiseur

import "lem-in/simulateur"

// DonneesVisualiseur contient toutes les données nécessaires pour la visualisation
type DonneesVisualiseur struct {
	NbFourmis    int                      `json:"nbFourmis"`
	Salles       []SalleJSON              `json:"salles"`
	Liens        []LienJSON               `json:"liens"`
	Chemins      [][]string               `json:"chemins"`
	Distribution []int                    `json:"distribution"`
	Mouvements   [][]simulateur.Mouvement `json:"mouvements"`
}

type SalleJSON struct {
	Nom  string `json:"nom"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Type string `json:"type"`
}

type LienJSON struct {
	Salle1 string `json:"salle1"`
	Salle2 string `json:"salle2"`
}
