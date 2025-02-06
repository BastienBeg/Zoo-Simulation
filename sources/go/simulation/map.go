package simulation

import (
	"fmt"
	"math/rand"
)

// Pour la map on mettra des entiers
// dans une matrice où chaque entiers représente un element

// Fonction permettant de créer la taille des cages voulues par l'utilisateur avec les taille de map

// Entrer :
//   - numberOfCage : Nombre de cages
//   - mapWidth : Largeur de la map
//   - mapHeight : Hauteur de la map
//   - exitWidth : Largeur des sorties
//   - cageWidth : largeur des cages
//   - cageHeigth : Hauteur des cages

func CreateMapFromView(numberOfCage, mapWidth, mapHeight, exitWidth, cageWidth, cageHeight int) (n_map *Map) {
	// Créer la map selon les paramètres définis

	// Création de la map et sans grille pour l'instant
	n_map = &Map{mapWidth, mapHeight, nil, make([]*CageData, 0), make([]*ExitData, 0)}

	// Création de la grille avec des tableaux
	n_map.Grille = make([][]int, mapHeight)

	for col := range n_map.Grille {
		n_map.Grille[col] = make([]int, mapWidth)
	}

	// Initialisation de la map
	n_map.InitializeMapFromView(numberOfCage, mapWidth, mapHeight, exitWidth, cageWidth, cageHeight)

	return
}

func NewMap() (n_map *Map) {

	n_map = &Map{MapWidth, MapHeight, nil, make([]*CageData, 0), make([]*ExitData, 0)}
	n_map.Grille = make([][]int, MapWidth)
	for col := range n_map.Grille {
		n_map.Grille[col] = make([]int, MapHeight)
	}

	// Creation de la map
	n_map.InitializeMap()

	return
}

func (m *Map) InitializeMap() {
	m.InitializeWalls()
	m.InitializeExit()
	//m.InitializeCageAndCageDoor()
	m.GenerateRandomCages(NumberOfCage)
}

// Initialization de la map avec la vue
func (m *Map) InitializeMapFromView(numberOfCage, mapWidth, mapHeight, exitWidth, cageWidth, cageHeight int) {

	m.InitializeWallsFromView(exitWidth)
	m.InitializeExitFromView(exitWidth)
	//m.InitializeCageAndCageDoor()
	m.GenerateRandomCagesFromView(numberOfCage, cageHeight, cageWidth)
}

// Fonction permetant de génerer des cages de manières aléatoires sur la map
func (m *Map) GenerateRandomCagesFromView(numberOfCage, cageHeight, cageWidth int) {
	for i := 0; i < numberOfCage; i++ {
		cageWidthReal := 4
		if cageWidth-4 != 0 {
			cageWidthReal += rand.Intn(cageWidth - 3)
		}

		cageHeightReal := 4
		if cageHeight-4 != 0 {
			cageHeightReal += rand.Intn(cageHeight - 3)
		}

		nb_tent := 0
		for nb_tent < 5000 {
			x := rand.Intn(m.MaxWidth-cageWidthReal-2) + 1
			y := rand.Intn(m.MaxHeight-cageHeightReal-2) + 1

			if m.CanPlaceCage(x, y, cageWidthReal, cageHeightReal, 2) {
				centerX := x + cageWidthReal/2
				centerY := y + cageHeightReal/2
				doorPosition := m.GenerateDoor(x, y, cageWidthReal, cageHeightReal)

				m.PlaceCage(PositionInt{X: centerX, Y: centerY}, cageWidthReal, cageHeightReal, doorPosition, i+1)
				break
			}
			nb_tent++
		}
	}
}

// Fonction permetant de génerer des cages de manières aléatoires sur la map
func (m *Map) GenerateRandomCages(count int) {
	for i := 0; i < count; i++ {
		cageWidth := rand.Intn(4) + 4  // Largeur entre 2 et 5
		cageHeight := rand.Intn(4) + 4 // Hauteur entre 2 et 5

		for {
			x := rand.Intn(m.MaxWidth-cageWidth-2) + 1
			y := rand.Intn(m.MaxHeight-cageHeight-2) + 1

			if m.CanPlaceCage(x, y, cageWidth, cageHeight, 1) {
				centerX := x + cageWidth/2
				centerY := y + cageHeight/2
				doorPosition := m.GenerateDoor(x, y, cageWidth, cageHeight)

				m.PlaceCage(PositionInt{X: centerX, Y: centerY}, cageWidth, cageHeight, doorPosition, i+1)
				break
			}
		}
	}
}

func (m *Map) CanPlaceCage(x, y, width, height, buffer int) bool {
	// Vérifie si les cases nécessaires sont libres avec une zone tampon
	for i := -buffer; i < height+buffer; i++ {
		for j := -buffer; j < width+buffer; j++ {
			checkX := x + j
			checkY := y + i
			if checkX < 0 || checkY < 0 || checkY >= len(m.Grille) || checkX >= len(m.Grille[0]) {
				// Hors de la grille
				return false
			}
			// Vérifie que l'emplacement est libre (par exemple, Path)
			if m.Grille[checkY][checkX] != Path {
				return false
			}
		}
	}
	return true
}

func (m *Map) GenerateDoor(x, y, width, height int) PositionInt {
	side := rand.Intn(4) // Choisir un côté aléatoire : 0=haut, 1=bas, 2=gauche, 3=droite
	switch side {
	case 0: // Haut
		return PositionInt{X: x + 1 + rand.Intn(width-2), Y: y} // Éviter les coins
	case 1: // Bas
		return PositionInt{X: x + 1 + rand.Intn(width-2), Y: y + height - 1} // Éviter les coins
	case 2: // Gauche
		return PositionInt{X: x, Y: y + 1 + rand.Intn(height-2)} // Éviter les coins
	case 3: // Droite
		return PositionInt{X: x + width - 1, Y: y + 1 + rand.Intn(height-2)} // Éviter les coins
	}
	return PositionInt{} // Ne devrait jamais arriver
}

func (m *Map) PlaceCage(center PositionInt, width, height int, door PositionInt, id int) {
	// Remplir les cases de la cage
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			currentX := center.X - width/2 + j
			currentY := center.Y - height/2 + i
			if currentX == door.X && currentY == door.Y {
				m.Grille[currentY][currentX] = CageDoor // Marquer la porte
			} else if i == 0 || i == height-1 || j == 0 || j == width-1 {
				m.Grille[currentY][currentX] = Cage // Marquer les murs de la cage
			} else {
				m.Grille[currentY][currentX] = Grass // Marquer l'intérieur de la cage
			}
		}
	}

	// Ajouter la cage à la liste
	m.Cages = append(m.Cages, &CageData{
		ID:       id,
		Position: PositionInt{center.X - width/2, center.Y - height/2},
		Width:    width,
		Height:   height,
		Door: []DoorData{
			{
				ID:       id,
				Position: door,
				Width:    1,
				Height:   1,
				IsLocked: Lockable{
					Islockable: true,
					Keys:       []string{fmt.Sprintf("key_exit_%d", 5)},
				}},
		},
	})
}

func (m *Map) InitializeWalls() {

	// Bords verticaux (gauche et droite)

	// Avant sortie
	for i := 0; i < (m.getMaxHeight()/2 - ExitWidth/2); i++ {

		for j := 0; j < WallWidth; j++ {
			m.Grille[i][j] = Wall
			m.Grille[i][m.getMaxWidth()-1-j] = Wall
		}

	}

	// Après sortie
	for i := (m.getMaxHeight()/2 + ExitWidth/2); i < m.getMaxHeight(); i++ {

		for j := 0; j < WallWidth; j++ {
			m.Grille[i][j] = Wall
			m.Grille[i][m.getMaxWidth()-1-j] = Wall
		}
	}

	// Bords horizontaux (haut et bas)
	for j := WallWidth; j < m.getMaxWidth()/2-ExitWidth/2; j++ {
		for i := 0; i < WallWidth; i++ {
			m.Grille[i][j] = Wall
			m.Grille[m.getMaxHeight()-1-i][j] = Wall
		}
	}

	for j := m.getMaxWidth()/2 + ExitWidth/2; j < m.getMaxWidth(); j++ {
		for i := 0; i < WallWidth; i++ {
			m.Grille[i][j] = Wall
			m.Grille[m.getMaxHeight()-1-i][j] = Wall
		}

	}
}

func (m *Map) InitializeWallsFromView(exitWidth int) {

	// Bords verticaux (gauche et droite)

	// Avant sortie
	for i := 0; i < (m.getMaxHeight()/2 - exitWidth/2); i++ {

		for j := 0; j < WallWidth; j++ {
			m.Grille[i][j] = Wall
			m.Grille[i][m.getMaxWidth()-1-j] = Wall
		}

	}
	// Après sortie
	for i := (m.getMaxHeight()/2 + exitWidth/2); i < m.getMaxHeight(); i++ {

		for j := 0; j < WallWidth; j++ {
			m.Grille[i][j] = Wall
			m.Grille[i][m.getMaxWidth()-1-j] = Wall
		}
	}

	// Bords horizontaux (haut et bas)
	for j := WallWidth; j < m.getMaxWidth()/2-exitWidth/2; j++ {
		for i := 0; i < WallWidth; i++ {
			m.Grille[i][j] = Wall
			m.Grille[m.getMaxHeight()-1-i][j] = Wall
		}
	}

	for j := m.getMaxWidth()/2 + exitWidth/2; j < m.getMaxWidth(); j++ {
		for i := 0; i < WallWidth; i++ {
			m.Grille[i][j] = Wall
			m.Grille[m.getMaxHeight()-1-i][j] = Wall
		}

	}

}

func (m *Map) InitializeExit() {
	exitID := 1

	// Fonction générique pour ajouter une sortie
	addExit := func(xStart, yStart, width, height int) {
		for i := 0; i < height; i++ {
			for j := 0; j < width; j++ {
				m.Grille[xStart+i][yStart+j] = Exit
			}
		}

		m.Exits = append(m.Exits, &ExitData{
			ID: exitID,
			Position: PositionInt{
				X: xStart,
				Y: yStart,
			},
			Width:  width,
			Height: height,
			IsLocked: Lockable{
				Islockable: true,
				Keys:       []string{fmt.Sprintf("key_exit_%d", exitID)},
			},
		})
		exitID++
	}

	// Ajoute les sorties verticales
	addVerticalExits := func() {
		xStart := m.getMaxHeight()/2 - ExitWidth/2
		addExit(xStart, 0, WallWidth, ExitWidth)                         // Sortie gauche
		addExit(xStart, m.getMaxWidth()-WallWidth, WallWidth, ExitWidth) // Sortie droite
	}

	// Ajoute les sorties horizontales
	addHorizontalExits := func() {
		yStart := m.getMaxWidth()/2 - ExitWidth/2
		addExit(0, yStart, ExitWidth, WallWidth)                          // Sortie haut
		addExit(m.getMaxHeight()-WallWidth, yStart, ExitWidth, WallWidth) // Sortie bas
	}

	// Initialiser toutes les sorties
	addVerticalExits()
	addHorizontalExits()
}

func (m *Map) InitializeExitFromView(exitWidth int) {
	exitID := 1

	// Fonction générique pour ajouter une sortie
	addExit := func(xStart, yStart, width, height int) {
		for i := 0; i < height; i++ {
			for j := 0; j < width; j++ {
				m.Grille[xStart+i][yStart+j] = Exit
			}
		}

		m.Exits = append(m.Exits, &ExitData{
			ID: exitID,
			Position: PositionInt{
				X: xStart,
				Y: yStart,
			},
			Width:  width,
			Height: height,
			IsLocked: Lockable{
				Islockable: true,
				Keys:       []string{fmt.Sprintf("key_exit_%d", exitID)},
			},
		})
		exitID++
	}

	// Ajoute les sorties verticales
	addVerticalExits := func() {
		xStart := m.getMaxHeight()/2 - exitWidth/2
		addExit(xStart, 0, WallWidth, exitWidth)                         // Sortie gauche
		addExit(xStart, m.getMaxWidth()-WallWidth, WallWidth, exitWidth) // Sortie droite
	}

	// Ajoute les sorties horizontales
	addHorizontalExits := func() {
		yStart := m.getMaxWidth()/2 - exitWidth/2
		addExit(0, yStart, exitWidth, WallWidth)                          // Sortie haut
		addExit(m.getMaxHeight()-WallWidth, yStart, exitWidth, WallWidth) // Sortie bas
	}

	// Initialiser toutes les sorties
	addVerticalExits()
	addHorizontalExits()
}

func (m *Map) InitializeElementCage(startHeight, endHeight int, leftCol, rightCol int, elem int) {
	for i := startHeight; i < endHeight; i++ {
		for j := leftCol; j < rightCol; j++ {
			if j == leftCol || j == rightCol-1 || i == startHeight || i == endHeight-1 {
				m.Grille[i][j] = elem
			} else if elem == Cage { // Si cage remplis avec de l'herbe
				m.Grille[i][j] = Grass
			}
		}
	}
}

func (m *Map) CreateCageData(cageID *int, startPos PositionInt, doorPos []PositionInt, width, height int, doorWidth int) {

	// Création des données de portes

	// Créer des portes pour toutes les positions
	doorData := []DoorData{}
	for _, door := range doorPos {
		actualdoordata := DoorData{
			ID:       0,
			Position: door,
			Height:   doorWidth,
			Width:    doorWidth,
			IsLocked: Lockable{
				Islockable: true,
				Keys:       []string{fmt.Sprintf("key_exit_%d", *cageID)},
			},
		}

		doorData = append(doorData, actualdoordata)

	}

	// Création de la cage et ajout à la map
	m.Cages = append(m.Cages, &CageData{
		ID:       *cageID,
		Position: startPos,
		Door:     doorData,
		Width:    width,
		Height:   height,
	})
	*cageID++
}

// Améliorer avec ces fonctions notre code

func (m *Map) InitializeCageAndCageDoor() {
	CageID := 1
	m.InitializeTopCage(&CageID)
	m.InitializeBottomCage(&CageID)
	m.InitializeMidCage(&CageID)
	m.InitializeCenterCage(&CageID)
}

func (m *Map) CreateCage(
	cageID *int, // Identifiant unique de la cage
	cageWidth, cageHeight int, // Dimensions de la cage
	doorWidth int, // Largeur de chaque porte
	cageX, cageY int, // Position de départ de la cage (coin supérieur gauche)
	doors []PositionInt, // Slice des positions des portes (coordonnées x, y)
	doorVert bool, // Orientation des portes (true = vertical, false = horizontal)
) {
	// Calcul des positions pour la cage
	cageTop := cageY
	cageBottom := cageY + cageHeight
	cageLeft := cageX
	cageRight := cageX + cageWidth

	// Création de la cage
	m.InitializeElementCage(cageTop, cageBottom, cageLeft, cageRight, Cage)

	// Placement des portes
	for _, door := range doors {
		doorTop := door.Y
		doorBottom := door.Y
		doorLeft := door.X
		doorRight := door.X

		if doorVert {
			// Porte verticale
			doorBottom += doorWidth
			doorRight++
		} else {
			// Porte horizontale
			doorRight += doorWidth
			doorBottom++
		}

		// Placement de la porte
		m.InitializeElementCage(doorTop, doorBottom, doorLeft, doorRight, CageDoor)
	}

	// Création des données associées à la cage
	m.CreateCageData(
		cageID,
		PositionInt{X: cageX, Y: cageY}, // Position de départ de la cage
		doors,
		cageWidth,
		cageHeight,
		doorWidth,
	)
}

func (m *Map) InitializeBottomCage(CageID *int) {

	// Première cage à gauche

	// Cage du haut
	m.CreateCage(
		CageID,
		BottomCageWidth+CageWidth*2,
		BottomCageHeigth+CageWidth*2,
		DoorCageWidth,
		m.getMaxWidth()/4-BottomCageWidth-CageWidth,
		3*m.getMaxHeight()/4+CageWidth,
		[]PositionInt{{X: m.getMaxWidth()/4 - DoorCageWidth/2,
			Y: 3*m.getMaxHeight()/4 + 2*CageWidth + BottomCageHeigth}},
		false,
	)

	// cage du bas
	m.CreateCage(
		CageID,
		BottomCageWidth+CageWidth*2,
		BottomCageHeigth+CageWidth*2,
		DoorCageWidth,
		m.getMaxWidth()/4-BottomCageWidth-CageWidth,
		3*m.getMaxHeight()/4-BottomCageHeigth-CageWidth,
		[]PositionInt{{X: m.getMaxWidth()/4 - DoorCageWidth/2,
			Y: 3*m.getMaxHeight()/4 - BottomCageHeigth - CageWidth},
		},
		false,
	)

	// Cage de droite

	// Cage du haut
	m.CreateCage(
		CageID,
		BottomCageWidth+CageWidth*2,
		BottomCageHeigth+CageWidth*2,
		DoorCageWidth,
		3*m.getMaxWidth()/4-BottomCageWidth-CageWidth,
		3*m.getMaxHeight()/4+CageWidth,
		[]PositionInt{{X: 3*m.getMaxWidth()/4 - DoorCageWidth/2,
			Y: 3*m.getMaxHeight()/4 + 2*CageWidth + BottomCageHeigth}},
		false,
	)

	// cage du bas
	m.CreateCage(
		CageID,
		BottomCageWidth+CageWidth*2,
		BottomCageHeigth+CageWidth*2,
		DoorCageWidth,
		3*m.getMaxWidth()/4-BottomCageWidth-CageWidth,
		3*m.getMaxHeight()/4-BottomCageHeigth-CageWidth,
		[]PositionInt{{X: 3*m.getMaxWidth()/4 - DoorCageWidth/2,
			Y: 3*m.getMaxHeight()/4 - BottomCageHeigth - CageWidth}},
		false,
	)

}

func (m *Map) InitializeTopCage(CageID *int) {

	// Première cage à gauche

	// Cage de gauche
	m.CreateCage(
		CageID,
		TopCageHeigth+CageWidth*2,
		TopCageWidth+CageWidth*2,
		DoorCageWidth,
		m.getMaxWidth()/4-TopCageWidth-CageWidth,
		m.getMaxHeight()/4-TopCageHeigth-CageWidth,
		[]PositionInt{{X: m.getMaxWidth()/4 - TopCageWidth - CageWidth, Y: m.getMaxHeight()/4 - DoorCageWidth}},
		true)

	// Cage de haut à gauche
	m.CreateCage(
		CageID,
		TopCageWidth+CageWidth*2,
		(TopCageHeigth)/2+CageWidth,
		DoorCageWidth,
		m.getMaxWidth()/4+CageWidth-1,
		m.getMaxHeight()/4-TopCageHeigth-CageWidth,
		[]PositionInt{{X: m.getMaxWidth()/4 + CageWidth - 1 + 4, Y: m.getMaxHeight()/4 - TopCageHeigth - CageWidth}},
		false)

	// Cage du bas à gauche
	m.CreateCage(
		CageID,
		TopCageWidth+CageWidth*2,
		(TopCageHeigth)/2+CageWidth,
		DoorCageWidth,
		m.getMaxWidth()/4+CageWidth-1,
		m.getMaxHeight()/4-(TopCageHeigth)/2-1,
		[]PositionInt{{X: m.getMaxWidth()/4 + CageWidth - 1 + 4, Y: m.getMaxHeight()/4 + CageWidth - 2}},
		false)

	// Cage de droite
	m.CreateCage(
		CageID,
		TopCageHeigth+CageWidth*2,
		TopCageWidth+CageWidth*2,
		DoorCageWidth,
		3*m.getMaxWidth()/4+CageWidth-2,
		m.getMaxHeight()/4-TopCageHeigth-CageWidth,
		[]PositionInt{{X: 3*m.getMaxWidth()/4 + TopCageWidth + 3*CageWidth - 3, Y: m.getMaxHeight()/4 - DoorCageWidth}},
		true)

	// Cage de haut à gauche
	m.CreateCage(
		CageID,
		TopCageWidth+CageWidth*2,
		(TopCageHeigth)/2+CageWidth,
		DoorCageWidth,
		3*m.getMaxWidth()/4-TopCageWidth-CageWidth-1,
		m.getMaxHeight()/4-TopCageHeigth-CageWidth,
		[]PositionInt{{X: 3*m.getMaxWidth()/4 - TopCageWidth - CageWidth - 1 + 2, Y: m.getMaxHeight()/4 - TopCageHeigth - CageWidth}},
		false)

	// Cage du bas à gauche
	m.CreateCage(
		CageID,
		TopCageWidth+CageWidth*2,
		(TopCageHeigth)/2+CageWidth,
		DoorCageWidth,
		3*m.getMaxWidth()/4-TopCageWidth-CageWidth-1,
		m.getMaxHeight()/4-(TopCageHeigth)/2-1,
		[]PositionInt{{X: 3*m.getMaxWidth()/4 - TopCageWidth - CageWidth - 1 + 2, Y: m.getMaxHeight()/4 + CageWidth - 2}},
		false)

}

func (m *Map) InitializeMidCage(CageID *int) {

	// Première cage à gauche
	m.CreateCage(
		CageID,
		MidCageWidth+CageWidth*2,
		MidCageHeigth+CageWidth*2,
		DoorCageWidth,
		m.getMaxWidth()/4-MidCageWidth-CageWidth,
		m.getMaxHeight()/2-MidCageHeigth-CageWidth,
		[]PositionInt{{X: m.getMaxWidth()/4 - MidCageWidth - CageWidth, Y: m.getMaxHeight()/2 - DoorCageWidth}},
		true)

	// Deuxième cage à droite
	m.CreateCage(
		CageID,
		MidCageWidth+CageWidth*2,
		MidCageHeigth+CageWidth*2,
		DoorCageWidth,
		3*m.getMaxWidth()/4-MidCageWidth-CageWidth,
		m.getMaxHeight()/2-MidCageHeigth-CageWidth,
		[]PositionInt{{X: 3*m.getMaxWidth()/4 + CageWidth - 1,
			Y: m.getMaxHeight()/2 - DoorCageWidth}},
		true,
	)

}

func (m *Map) InitializeCenterCage(CageID *int) {
	// Première cage à gauche
	m.CreateCage(
		CageID,
		CenterCageSquare+CageWidth*2,
		CenterCageSquare+CageWidth*2,
		DoorCageWidth,
		m.getMaxWidth()/2-CenterCageSquare-CageWidth,
		m.getMaxHeight()/2-CenterCageSquare-CageWidth,
		[]PositionInt{{X: m.getMaxWidth()/2 - CenterCageSquare - CageWidth,
			Y: m.getMaxHeight()/2 - DoorCageWidth}},
		true,
	)
}

func (m Map) getMaxHeight() int {
	return m.MaxHeight
}

func (m Map) getMaxWidth() int {
	return m.MaxWidth
}

func (m Map) GetMapPos(pos PositionInt) StaticElement {
	return elementProperties[m.Grille[pos.Y][pos.X]]
}

func (m Map) GetCageAtpos(pos PositionFloat) (CageData, bool) {
	posNew := PositionFloatToInt(pos) // Convertir la position en entiers
	//fmt.Println("-------------------", posNew)
	for _, cageData := range m.Cages {
		// Vérifie si la position est à l'intérieur de la cage
		if posNew.X >= cageData.Position.X && posNew.X < cageData.Position.X+cageData.Width &&
			posNew.Y >= cageData.Position.Y && posNew.Y < cageData.Position.Y+cageData.Height {
			return *cageData, true
		}
	}
	return CageData{}, false
}
