// Package simulateur gère la simulation du mouvement des fourmis
//
// Ce module doit :
// - Distribuer les fourmis sur les différents chemins disponibles
// - Calculer l'ordre optimal de mouvement pour minimiser les tours
// - Gérer les conflits (une salle = une fourmi max, sauf start/end)
// - Suivre le mouvement de chaque fourmi tour par tour
// - Optimiser le flux pour réduire le nombre total de tours

package simulateur

type Fourmi struct {
	ID            int      // Numéro de fourmis
	Position      string   // Salle actuelle
	Chemin        []string // chemin que suit la fourmis
	EtapeActuelle int      // Index dans le chemin
	EstArrivee    bool     // True si la fourmi a atteint End
}

type Mouvement struct {
	FourmiID int    // ID de la fourmi qui bouge
	Salle    string // Nom de la salle d'arrivée
}

// SimulerMouvements simule le mouvement des fourmis et retourne tous les tours
func SimulerMouvements(chemins [][]string, nbFourmis int, distribution []int) [][]Mouvement {
	if len(chemins) == 0 || len(distribution) == 0 {
		return nil
	}

	// Initialiser les fourmis selon la distribution
	fourmis := initialiserFourmisAvecDistribution(chemins, nbFourmis, distribution)
	
	var tousTours [][]Mouvement

	// Simuler tour par tour jusqu'à ce que toutes les fourmis arrivent
	for {
		mouvementsTour := []Mouvement{}
		sallesOccupees := make(map[string]bool)
		tunnelsUtilises := make(map[string]bool) // Nouveauté : suivre les tunnels utilisés

		toutesArrivees := true
		
		// Parcourir toutes les fourmis
		for _, fourmi := range fourmis {
			if fourmi.EstArrivee {
				continue
			}
			
			toutesArrivees = false
			
			// Vérifier si la fourmi peut avancer
			if fourmi.EtapeActuelle < len(fourmi.Chemin)-1 {
				salleActuelle := fourmi.Chemin[fourmi.EtapeActuelle]
				prochaineSalle := fourmi.Chemin[fourmi.EtapeActuelle+1]
				
				// Créer l'identifiant du tunnel (bidirectionnel)
				tunnel1 := salleActuelle + "-" + prochaineSalle
				tunnel2 := prochaineSalle + "-" + salleActuelle
				
				// Vérifier si le tunnel et la salle de destination sont libres
				tunnelLibre := !tunnelsUtilises[tunnel1] && !tunnelsUtilises[tunnel2]
				salleLibre := !sallesOccupees[prochaineSalle] || prochaineSalle == fourmi.Chemin[len(fourmi.Chemin)-1]
				
				if tunnelLibre && salleLibre {
					// Marquer le tunnel comme utilisé
					tunnelsUtilises[tunnel1] = true
					tunnelsUtilises[tunnel2] = true
					
					// Marquer la salle de destination comme occupée (sauf end)
					if prochaineSalle != fourmi.Chemin[len(fourmi.Chemin)-1] {
						sallesOccupees[prochaineSalle] = true
					}
					
					// Déplacer la fourmi
					fourmi.Position = prochaineSalle
					fourmi.EtapeActuelle++
					
					// Enregistrer le mouvement
					mouvementsTour = append(mouvementsTour, Mouvement{
						FourmiID: fourmi.ID,
						Salle:    prochaineSalle,
					})
					
					// Vérifier si la fourmi est arrivée
					if prochaineSalle == fourmi.Chemin[len(fourmi.Chemin)-1] {
						fourmi.EstArrivee = true
					}
				}
			}
		}
		
		// Ajouter les mouvements de ce tour s'il y en a
		if len(mouvementsTour) > 0 {
			tousTours = append(tousTours, mouvementsTour)
		}
		
		// Arrêter si toutes les fourmis sont arrivées
		if toutesArrivees {
			break
		}
	}
	
	return tousTours
}

// initialiserFourmisAvecDistribution crée les fourmis selon la distribution optimale
func initialiserFourmisAvecDistribution(chemins [][]string, nbFourmis int, distribution []int) []*Fourmi {
	fourmis := make([]*Fourmi, nbFourmis)
	fourmiID := 1
	
	// Distribuer les fourmis sur les chemins selon la distribution
	for i, chemin := range chemins {
		nbFourmisSurChemin := distribution[i]
		
		for j := 0; j < nbFourmisSurChemin; j++ {
			fourmis[fourmiID-1] = &Fourmi{
				ID:            fourmiID,
				Position:      chemin[0], // Commence à start
				Chemin:        chemin,
				EtapeActuelle: 0,
				EstArrivee:    false,
			}
			fourmiID++
		}
	}
	
	return fourmis
}
