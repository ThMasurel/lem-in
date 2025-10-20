package analyseur

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// AnalyserEntree parse un fichier d'entrée et retourne les données structurées
func AnalyserEntree(nomFichier string) (*DonneesEntree, error) {
	file, err := os.Open(nomFichier)
	if err != nil {
		return nil, ErrFichierIntrouvable
	}
	defer file.Close()

	donnees := &DonneesEntree{}
	scanner := bufio.NewScanner(file)
	ligneNum := 0
	prochainEstStart := false
	prochainEstEnd := false

	for scanner.Scan() {
		ligne := strings.TrimSpace(scanner.Text())
		ligneNum++

		// Ignorer les commentaires simples (pas ##start ou ##end)
		if strings.HasPrefix(ligne, "#") && !strings.HasPrefix(ligne, "##") {
			continue
		}

		// Première ligne : nombre de fourmis
		if ligneNum == 1 {
			if err := analyserNbFourmis(ligne, donnees); err != nil {
				return nil, err
			}
			continue
		}

		// Marqueurs spéciaux
		if ligne == "##start" {
			prochainEstStart = true
			continue
		}
		if ligne == "##end" {
			prochainEstEnd = true
			continue
		}

		// Liens (contiennent un tiret)
		if strings.Contains(ligne, "-") {
			if err := analyserLien(ligne, donnees); err != nil {
				return nil, err
			}
			continue
		}

		// Salles (au moins 3 champs : nom x y)
		if len(strings.Fields(ligne)) >= 3 {
			err := analyserSalle(ligne, donnees, prochainEstStart, prochainEstEnd)
			if err != nil {
				return nil, err
			}
			prochainEstStart = false
			prochainEstEnd = false
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, ErrFormatInvalide
	}

	return donnees, validerDonnees(donnees)
}

// analyserNbFourmis parse et valide le nombre de fourmis
func analyserNbFourmis(ligne string, donnees *DonneesEntree) error {
	nb, err := strconv.Atoi(ligne)
	if err != nil || nb <= 0 {
		return ErrNbFourmisInvalide
	}
	donnees.NbFourmis = nb
	return nil
}

// analyserSalle parse une ligne de salle et détermine son type
func analyserSalle(ligne string, donnees *DonneesEntree, estStart, estEnd bool) error {
	champs := strings.Fields(ligne)
	if len(champs) < 3 {
		return ErrSalleInvalide
	}

	nom := champs[0]
	
	// Validation du nom de salle
	if strings.HasPrefix(nom, "L") || strings.HasPrefix(nom, "#") {
		return ErrNomSalleInterdit
	}
	if nom == "" || strings.ContainsAny(nom, " \t") {
		return ErrSalleInvalide
	}
	
	x, errX := strconv.Atoi(champs[1])
	y, errY := strconv.Atoi(champs[2])

	if errX != nil || errY != nil {
		return ErrSalleInvalide
	}

	// Déterminer le type de salle
	typeSalle := SalleNormale
	if estStart {
		typeSalle = SalleStart
		donnees.SalleStart = nom
	} else if estEnd {
		typeSalle = SalleEnd
		donnees.SalleEnd = nom
	}

	salle := Salle{
		Nom:  nom,
		X:    x,
		Y:    y,
		Type: typeSalle,
	}

	donnees.Salles = append(donnees.Salles, salle)
	return nil
}

// analyserLien parse une ligne de lien entre deux salles
func analyserLien(ligne string, donnees *DonneesEntree) error {
	parties := strings.Split(ligne, "-")
	if len(parties) != 2 {
		return ErrLienInvalide
	}

	salle1 := strings.TrimSpace(parties[0])
	salle2 := strings.TrimSpace(parties[1])

	if salle1 == "" || salle2 == "" {
		return ErrLienInvalide
	}

	lien := Lien{
		Salle1: salle1,
		Salle2: salle2,
	}

	donnees.Liens = append(donnees.Liens, lien)
	return nil
}

// validerDonnees vérifie que les données parsées sont cohérentes
func validerDonnees(donnees *DonneesEntree) error {
	// Vérifier qu'on a une salle de départ
	if donnees.SalleStart == "" {
		return ErrPasDeStart
	}

	// Vérifier qu'on a une salle d'arrivée
	if donnees.SalleEnd == "" {
		return ErrPasDeEnd
	}

	// Vérifier qu'on a au moins une salle
	if len(donnees.Salles) == 0 {
		return ErrFormatInvalide
	}

	// Vérifier que start et end existent dans les salles
	startTrouve := false
	endTrouve := false
	for _, salle := range donnees.Salles {
		if salle.Nom == donnees.SalleStart {
			startTrouve = true
		}
		if salle.Nom == donnees.SalleEnd {
			endTrouve = true
		}
	}

	if !startTrouve {
		return ErrPasDeStart
	}
	if !endTrouve {
		return ErrPasDeEnd
	}

	return nil
}
