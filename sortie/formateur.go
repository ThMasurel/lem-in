// Package sortie gère le formatage et l'affichage des résultats
//
// Ce module doit :
// - Afficher d'abord les données d'entrée (reproduction du fichier)  
// - Formatter les mouvements au format : "L1-salle L2-salle"
// - Afficher tour par tour les déplacements des fourmis
// - Respecter le format de sortie exact attendu

package sortie

import (
	"bufio"
	"fmt"
	"lem-in/analyseur"
	"lem-in/simulateur"
	"os"
	"strings"
)

// AfficherResultat affiche le résultat final selon les spécifications lem-in
func AfficherResultat(donnees *analyseur.DonneesEntree, tours [][]simulateur.Mouvement, fichier string) {
	// 1. Afficher le contenu du fichier original
	fmt.Print(lireFichierOriginal(fichier))
	
	// 2. Ligne vide pour séparer
	fmt.Println()
	
	// 3. Afficher les mouvements tour par tour
	for _, tour := range tours {
		mouvementsTour := []string{}
		for _, mouvement := range tour {
			mouvementsTour = append(mouvementsTour, fmt.Sprintf("L%d-%s", mouvement.FourmiID, mouvement.Salle))
		}
		fmt.Println(strings.Join(mouvementsTour, " "))
	}
}

// lireFichierOriginal lit et affiche le contenu du fichier d'entrée
func lireFichierOriginal(nomFichier string) string {
	file, err := os.Open(nomFichier)
	if err != nil {
		return ""
	}
	defer file.Close()

	var contenu strings.Builder
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		contenu.WriteString(scanner.Text())
		contenu.WriteString("\n")
	}
	
	return contenu.String()
}

// FormaterMouvementsTour formate les mouvements d'un tour
func FormaterMouvementsTour(tour []simulateur.Mouvement) string {
	if len(tour) == 0 {
		return ""
	}
	
	mouvements := make([]string, len(tour))
	for i, mouvement := range tour {
		mouvements[i] = fmt.Sprintf("L%d-%s", mouvement.FourmiID, mouvement.Salle)
	}
	
	return strings.Join(mouvements, " ")
}

// AfficherResultatPretty affiche le résultat avec un format amélioré et lisible
func AfficherResultatPretty(donnees *analyseur.DonneesEntree, tours [][]simulateur.Mouvement, fichier string, chemins [][]string, distribution []int) {
	// 1. Afficher les informations générales
	fmt.Printf("=== RÉSUMÉ DE LA SIMULATION ===\n")
	fmt.Printf("Fourmis à faire passer: %d\n", donnees.NbFourmis)
	fmt.Printf("Nombre de tours nécessaires: %d\n", len(tours))
	fmt.Printf("Nombre de chemins utilisés: %d\n", len(chemins))
	
	// 2. Afficher les chemins et leur distribution
	fmt.Printf("\n=== CHEMINS UTILISÉS ===\n")
	for i, chemin := range chemins {
		fmt.Printf("Chemin %d: %v (longueur: %d, fourmis: %d)\n", 
			i+1, chemin, len(chemin)-1, distribution[i])
	}
	
	// 3. Afficher le contenu du fichier original
	fmt.Printf("\n=== DONNÉES D'ENTRÉE ===\n")
	fmt.Print(lireFichierOriginal(fichier))
	
	// 4. Afficher les mouvements tour par tour avec numérotation
	fmt.Printf("\n=== SIMULATION DES MOUVEMENTS ===\n")
	for i, tour := range tours {
		mouvementsTour := []string{}
		for _, mouvement := range tour {
			mouvementsTour = append(mouvementsTour, fmt.Sprintf("L%d-%s", mouvement.FourmiID, mouvement.Salle))
		}
		fmt.Printf("t%d: %s\n", i+1, strings.Join(mouvementsTour, " / "))
	}
	
	fmt.Printf("\n✅ Simulation terminée ! Toutes les fourmis sont arrivées en %d tours.\n", len(tours))
}