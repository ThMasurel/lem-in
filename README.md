# 🐜 Lem-in

## 📖 Description

Lem-in est un projet d'optimisation de flux qui simule le déplacement de fourmis dans un système de salles connectées. Le programme trouve les chemins optimaux pour faire passer toutes les fourmis du point de départ au point d'arrivée en un minimum de tours.

## 👥 Créateurs

Ce projet a été développé par :
- **Kevin LOICHOT**
- **Thibaud MASUREL**
- **Paul BOUQUERET**

## 🚀 Installation

```bash
# Cloner le projet
git clone <repository-url>
cd lem-in

# Le projet utilise uniquement la bibliothèque standard de Go
# Aucune dépendance externe nécessaire
```

## 📋 Format du fichier d'entrée

### Exemple : `example01.txt`

```
10
##start
start 1 6
0 4 8
o 6 8
n 6 6
e 8 4
##end
end 11 6
start-0
0-o
o-n
n-end
```

### Structure

1. **Nombre de fourmis** : Première ligne
2. **Salles** : Format `nom x y`
   - `##start` : Marque la salle de départ
   - `##end` : Marque la salle d'arrivée
3. **Liens** : Format `salle1-salle2`

## 🎮 Commandes disponibles

### Mode standard (sortie format lem-in)
```bash
go run . <fichier> --standard
```
Affiche uniquement le format de sortie requis pour lem-in (données + mouvements).

### Mode pretty (sortie améliorée avec statistiques)
```bash
go run . <fichier>
```
Affiche les statistiques détaillées, les chemins utilisés et la représentation graphique.

### Mode visualisation (interface web interactive)
```bash
go run . <fichier> --visualize
```
Génère un fichier HTML interactif avec animation des fourmis en temps réel.

Le fichier est créé dans `web/template/lem-in-visualisation.html` et s'ouvre automatiquement dans votre navigateur.

## 📊 Exemples d'utilisation

```bash
# Exécution standard
go run . examples/example00.txt --standard

# Exécution avec statistiques
go run . examples/example01.txt

# Visualisation interactive
go run . examples/example01.txt --visualize
```

## 🗺️ Visualisation

Le mode `--visualize` génère une interface web interactive qui permet de :
- 🎬 Voir les fourmis se déplacer en temps réel avec animation fluide
- ⚡ Contrôler la vitesse (1x à 10x)
- ⏯️ Mettre en pause / Reprendre / Recommencer
- 📊 Afficher les statistiques en temps réel
- 🎨 Visualiser les différents chemins avec des couleurs
- 🐜 Suivre chaque fourmi individuellement

## 🏗️ Architecture du projet

```
lem-in/
├── main.go                      # Point d'entrée
├── analyseur/                   # Parsing du fichier d'entrée
│   ├── analyseur.go
│   └── types.go
├── graphe/                      # Représentation du graphe
│   └── graphe.go
├── chercheur_chemin/            # Algorithmes de recherche
│   └── chercheur_chemin.go
├── simulateur/                  # Simulation des mouvements
│   └── simulateur.go
├── sortie/                      # Formatage de la sortie
│   └── formateur.go
├── affichage/                   # Affichage terminal
│   ├── graphe.go
│   ├── utils.go
│   └── visualisation.go
├── visualiseur/                 # Visualisation web
│   ├── visualiseur.go
│   ├── types.go
│   ├── convertisseur.go
│   ├── navigateur.go
│   ├── template_css.go
│   ├── template_html.go
│   └── template_javascript.go
├── examples/                    # Fichiers de test
└── web/template/                # Fichiers HTML générés
```

## 🎯 Fonctionnalités

### Algorithmes implémentés
- ✅ Recherche de chemins disjoints (BFS/DFS)
- ✅ Distribution optimale des fourmis sur les chemins
- ✅ Simulation des mouvements avec gestion des collisions
- ✅ Optimisation du nombre de tours

### Règles de simulation
- Une fourmi par salle (sauf start et end)
- Un tunnel utilisé maximum une fois par tour
- Tous les mouvements simultanés affichés sur une ligne

### Gestion d'erreurs
- Validation du format du fichier
- Vérification de l'existence des salles start et end
- Détection des liens invalides
- Gestion des graphes impossibles

## 🧪 Tests

```bash
# Exemples valides
go run . examples/example00.txt --standard
go run . examples/example01.txt --standard
go run . examples/example02.txt --standard
go run . examples/example03.txt --standard
go run . examples/example04.txt --standard
go run . examples/example05.txt --standard

# Exemples invalides (doivent afficher une erreur)
go run . examples/badexample00.txt --standard
go run . examples/badexample01.txt --standard
```

## 📈 Performance

Le programme optimise le nombre de tours nécessaires pour faire passer toutes les fourmis :
- **example00** : 4 fourmis en 6 tours
- **example01** : 10 fourmis en 8 tours
- **example02** : 20 fourmis en 11 tours
- **example03** : 4 fourmis en 6 tours
- **example04** : 9 fourmis en 6 tours
- **example05** : 9 fourmis en 8 tours

## 📝 Format de sortie

```
<nombre_de_fourmis>
<données_du_fichier_original>

L1-salle L2-salle
L1-salle L2-salle L3-salle
...
```

Chaque ligne représente un tour, avec les mouvements au format `Lx-y` où :
- `x` = numéro de la fourmi
- `y` = nom de la salle de destination

## 🛠️ Technologies utilisées

- **Go 1.24.7**
- Bibliothèque standard uniquement (aucune dépendance externe)
- HTML5 / CSS3 / JavaScript (pour la visualisation)

## 📄 Licence

Projet réalisé dans le cadre de la formation Zone01.

## 🔗 Ressources

- [Sujet du projet](https://github.com/01-edu/public/tree/master/subjects/lem-in)
- [Documentation Go](https://golang.org/doc/)
