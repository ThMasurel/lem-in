package analyseur

import "errors"

// TypeSalle définit le type d'une salle
type TypeSalle int

const (
	SalleNormale TypeSalle = iota // iota = 0, s'incrémente automatiquement
	SalleStart                    // = 1 (implicite)
	SalleEnd                      // = 2 (implicite)
)

// Salle représente une salle avec ses coordonnées et son type
type Salle struct {
	Nom  string
	X    int
	Y    int
	Type TypeSalle
}

// Lien représente une connexion entre deux salles
type Lien struct {
	Salle1 string
	Salle2 string
}

// DonneesEntree contient toutes les données parsées du fichier d'entrée
type DonneesEntree struct {
	NbFourmis  int
	Salles     []Salle
	Liens      []Lien
	SalleStart string
	SalleEnd   string
}

// Erreurs spécifiques au parsing
var (
	ErrFormatInvalide     = errors.New("format de fichier invalide")
	ErrNbFourmisInvalide  = errors.New("nombre de fourmis invalide")
	ErrSalleInvalide      = errors.New("format de salle invalide")
	ErrNomSalleInterdit   = errors.New("nom de salle interdit (ne peut commencer par L ou #)")
	ErrLienInvalide       = errors.New("format de lien invalide")
	ErrPasDeStart         = errors.New("aucune salle de départ trouvée")
	ErrPasDeEnd           = errors.New("aucune salle d'arrivée trouvée")
	ErrFichierIntrouvable = errors.New("fichier introuvable")
)
