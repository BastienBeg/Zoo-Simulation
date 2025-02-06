package main

import (
	"time"
	env "zoo-panic/simulation"
)

const (
	Path     = 0
	Wall     = 1
	Cage     = 2
	Exit     = 3
	CageDoor = 4
	Grass    = 5
)

// getSimulationMap retourne une carte statique du zoo
func getSimulationMap() map[string]interface{} {
	m := env.NewMap()

	grid := m.Grille

	typeMapping := map[int]string{
		Path:     "Path",
		Wall:     "Wall",
		Cage:     "Cage",
		Exit:     "Exit",
		CageDoor: "CageDoor",
		Grass:    "Grass",
	}

	return map[string]interface{}{
		"width":       10,
		"height":      10,
		"grid":        grid,
		"typeMapping": typeMapping,
	}
}

// getSimulationState retourne l'état actuel de la simulation
func getSimulationState() map[string]interface{} {
	// Positions des agents
	animals := []map[string]interface{}{
		{"id": 1, "x": 4, "y": 4, "escaped": true},
		{"id": 2, "x": 3, "y": 3, "escaped": false},
	}

	visitors := []map[string]interface{}{
		{"id": 1, "x": 6, "y": 5, "isPanicked": false},
		{"id": 2, "x": 2, "y": 1, "isPanicked": true},
	}

	return map[string]interface{}{
		"animals":   animals,
		"visitors":  visitors,
		"timestamp": time.Now(),
	}
}
