# Lem-in

## 📖 Description

Ce projet analyse et traite les données de déplacement de fourmis dans un système de salles connectées.

## 👥 Créateurs

Ce projet a été développé par :
- Kevin Loichot
- Thibaud Masurel  
- Paul Bouqueret

## 📄 Format du fichier d'entrée

### Exemple : `example01.txt`

```
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1
```

## 🔍 Explication du format

### Nombre de fourmis
```
4
```
**4** représente le nombre de fourmis

### Salles

| Salle | Nom | Coordonnées (x, y) | Type |
|-------|-----|-------------------|------|
| `0 0 3` | 0 | (0, 3) | 🏁 Salle de départ |
| `2 2 5` | 2 | (2, 5) | ⚪ Salle normale |
| `3 4 0` | 3 | (4, 0) | ⚪ Salle normale |
| `1 8 3` | 1 | (8, 3) | 🎯 Salle de fin |

### Connexions entre salles

```
0-2  →  Salle 0 connectée à salle 2
2-3  →  Salle 2 connectée à salle 3  
3-1  →  Salle 3 connectée à salle 1 (fin)
```

## 🗺️ Visualisation du chemin

```
[Départ] 0 → 2 → 3 → 1 [Fin]
```