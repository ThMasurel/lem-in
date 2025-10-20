package affichage

// abs retourne la valeur absolue d'un entier
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// dessinerLien trace une ligne entre deux points avec l'algorithme de Bresenham
func dessinerLien(grille [][]rune, pos1, pos2 Point) {
	// Algorithme de Bresenham pour tracer une ligne
	x0, y0 := pos1.X, pos1.Y
	x1, y1 := pos2.X, pos2.Y

	dx := abs(x1 - x0)
	dy := abs(y1 - y0)

	var sx, sy int
	if x0 < x1 {
		sx = 1
	} else {
		sx = -1
	}
	if y0 < y1 {
		sy = 1
	} else {
		sy = -1
	}

	err := dx - dy
	x, y := x0, y0

	for {
		// Ne pas écraser les salles
		if y >= 0 && y < len(grille) && x >= 0 && x < len(grille[y]) {
			if grille[y][x] == ' ' {
				// Choisir le caractère selon la direction
				if dx > dy {
					grille[y][x] = '-'
				} else if dy > dx {
					grille[y][x] = '|'
				} else {
					if (sx > 0 && sy > 0) || (sx < 0 && sy < 0) {
						grille[y][x] = '\\'
					} else {
						grille[y][x] = '/'
					}
				}
			}
		}

		if x == x1 && y == y1 {
			break
		}

		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
}