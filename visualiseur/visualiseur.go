package visualiseur

import (
	"encoding/json"
	"fmt"
	"lem-in/analyseur"
	"lem-in/simulateur"
	"os"
)

// GenererVisualisationHTML génère un fichier HTML interactif avec animation
func GenererVisualisationHTML(donnees *analyseur.DonneesEntree, tours [][]simulateur.Mouvement, chemins [][]string, distribution []int) error {
	// Préparer les données au format JSON
	donneesVisu := convertirDonnees(donnees, tours, chemins, distribution)

	// Convertir en JSON
	donneesJSON, err := json.Marshal(donneesVisu)
	if err != nil {
		return fmt.Errorf("erreur lors de la conversion JSON: %v", err)
	}

	// Générer le contenu HTML
	contenuHTML := genererHTML(string(donneesJSON))

	// Créer le dossier web/template s'il n'existe pas
	err = os.MkdirAll("web/template", 0755)
	if err != nil {
		return fmt.Errorf("erreur lors de la création du dossier: %v", err)
	}

	// Sauvegarder dans un fichier
	nomFichier := "web/template/lem-in-visualisation.html"
	err = os.WriteFile(nomFichier, []byte(contenuHTML), 0644)
	if err != nil {
		return fmt.Errorf("erreur lors de l'écriture du fichier: %v", err)
	}

	fmt.Printf("\n✅ Fichier de visualisation généré: %s\n", nomFichier)

	// Ouvrir automatiquement dans le navigateur
	err = ouvrirNavigateur(nomFichier)
	if err != nil {
		fmt.Printf("⚠️  Impossible d'ouvrir automatiquement le navigateur: %v\n", err)
		fmt.Printf("📂 Veuillez ouvrir manuellement le fichier: %s\n", nomFichier)
	}

	return nil
}
