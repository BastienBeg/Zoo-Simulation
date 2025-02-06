package simulation

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"slices"
	"sort"
	"sync"
	"time"
)

// definition du type environnement
type Environment struct {
	Map                    *Map
	ListAgents             []Agent
	EventStream            chan map[string]interface{}
	ConflicEatingtManager  chan ConflictEatRequest
	ConflMoovementtManager chan ConflictMovementRequest
	Stats                  StatsEnv
	syncChans              *sync.Map
	Nbvisiteur             int
	NbGarde                int
}

// Constructeur du type environnement
func NewEnvironment(agts []Agent, numberOfCage, mapWidth, mapHeight, exitWidth, cageWidth, cageHeight int, numberOfGarde int) *Environment {

	env := &Environment{
		// Création de la map avec les paramètres voulues
		Map:                    CreateMapFromView(numberOfCage, mapWidth, mapHeight, exitWidth, cageWidth, cageHeight),
		ListAgents:             agts,
		EventStream:            make(chan map[string]interface{}, 100),
		ConflicEatingtManager:  StartConflictEatService(20),
		ConflMoovementtManager: StartConflictMooveService(100, 0.1),
		NbGarde:                numberOfGarde,
	}

	// Ajouter automatiquement un animal dans chaque cage
	rand.Seed(time.Now().UnixNano())
	species := []Espece{Elephant, Singe, Girafe} // espèces à simuler (ici 1/3 chances par espèce)

	for i, cage := range env.Map.Cages {
		animalType := species[rand.Intn(len(species))]
		animalID := fmt.Sprintf("A%d", i+1) // Générer un ID unique basé sur l'indice
		animal, err := NewAnimal(
			animalID,
			false, // Pas libre (dans une cage)
			PositionFloat{ // Position centrale de la cage
				X: float64(cage.Position.X) + 1,
				Y: float64(cage.Position.Y) + 1,
			},
			5,          // Distance de vue
			1.5,        // Champ de vision
			2.5,        // Vélocité
			animalType, // Espèce
			make(chan int),
			//*cage,
		)
		if err == nil {
			env.ListAgents = append(env.ListAgents, animal)
		}
	}

	for i := 0; i < env.NbGarde; i++ {
		garde, _ := NewGarde(
			fmt.Sprintf("G%d", i),
			TypeGarde(Classique),
			GetRandomObjectif(env.Map, PositionFloat{0, 0}, 20),
			5.,
			2.5,
			make(chan int),
		)
		env.ListAgents = append(env.ListAgents, garde)
	}

	return env
}

// Ajouter un agent à l'environnement
func (e *Environment) AddAgent(agent Agent) {
	e.ListAgents = append(e.ListAgents, agent)
}

func (e *Environment) UpdatePosition(v *Visiteur, newPos PositionFloat) {
	v.positionVisiteur = newPos
}

func (e *Environment) UpdatePositionAnimal(a *Animal, newPos PositionFloat) {
	a.positionAnimal = newPos
}

func (env *Environment) ProcessAction(action map[string]interface{}) bool {
	switch action["type"] {
	case "open_cage":
		x := int(action["x"].(float64))
		y := int(action["y"].(float64))
		return env.OpenCage(x, y)
	default:
		fmt.Println("Action inconnue pour l'environnement :", action["type"])
	}
	return false
}

func (env *Environment) OpenCage(x, y int) bool {
	//fmt.Println("va ouvrir la cage situé à", x, y)
	if env.Map.Grille[x][y] == CageDoor {
		env.Map.Grille[x][y] = CageDoorOpen
		//fmt.Printf("La porte de la cage à la position (%d, %d) est maintenant ouverte\n", x, y)
		for i, cage := range env.Map.Cages {
			for j, door := range cage.Door {
				if door.Position.X == y && door.Position.Y == x {
					// fmt.Println("hehoho")
					env.Map.Cages[i].Door[j].IsLocked.Islockable = false
					env.EventStream <- map[string]interface{}{
						"type": "open_cage",
						"x":    x,
						"y":    y,
					}
					return true
				}
			}
		}

	}
	return false
}

func (env *Environment) CloseCage(pos PositionInt) bool {
	// fmt.Println(pos)
	// fmt.Println(env.Map.Grille[pos.Y][pos.X])
	if env.Map.Grille[pos.Y][pos.X] == CageDoorOpen {
		env.Map.Grille[pos.Y][pos.X] = CageDoor
		// fmt.Printf("La porte de la cage à la position (%d, %d) est maintenant fermé\n", pos.X, pos.Y)
		for i, cage := range env.Map.Cages {
			for j, door := range cage.Door {
				if door.Position.X == pos.X && door.Position.Y == pos.Y {
					// fmt.Println("hehoho")
					env.Map.Cages[i].Door[j].IsLocked.Islockable = true
					env.EventStream <- map[string]interface{}{
						"type": "cage_closed",
						"x":    pos.X,
						"y":    pos.Y,
					}
					return true
				}
			}
		}
	}
	return false
}

func (env *Environment) GetExit() []PositionFloat {
	var exits []PositionFloat
	for y, row := range env.Map.Grille {
		for x, cell := range row {
			if cell == Exit {
				exits = append(exits, PositionFloat{X: float64(x), Y: float64(y)})
			}
		}
	}
	return exits
}

func (env *Environment) StopAgent(agtId string) {
	for i, agent := range env.ListAgents {
		if agent.Id() == agtId {
			close(agent.StopChan()) // Signal d'arrêt à la goroutine
			env.ListAgents = append(env.ListAgents[:i], env.ListAgents[i+1:]...)
			env.syncChans.Delete(agtId) // Supprimer le canal
			// log.Printf("Agent %s stopped and removed", agtId)
			return
		}
	}
	log.Printf("Agent %s not found", agtId)
}

// ----------- Fonctions de perception -----------

// Percept sans prendre en compte les obstacle qui empêchent de voir
func (e *Environment) GetInfoInSight_NoOpacity(pos PositionFloat, viewDistance int, directionAngle float64, angleView float64) (info PerceptionInfo) {
	for y := pos.Y - float64(viewDistance); y <= pos.Y+float64(viewDistance); y++ {
		for x := pos.X - float64(viewDistance); x <= pos.X+float64(viewDistance); x++ {
			currentPosFloat := PositionFloat{x, y}
			currentPosInt := PositionInt{int(x), int(y)}

			// Vérifier de ne pas se percept soi même
			if pos == currentPosFloat {
				continue
			}

			// Vérifier si la position est valide
			if !e.IsValidPosition(currentPosFloat) {
				continue
			}

			// Verifier la distance
			dist := Distance(pos, currentPosFloat)
			if dist > float64(viewDistance) {
				continue
			}

			// Verifier le champs de vision
			if !IsInVisionCone(pos, currentPosInt, directionAngle, angleView) {
				continue
			}

			mapObj := e.Map.GetMapPos(currentPosInt)
			// A définir selon la représentation de l'abscence d'obj
			if mapObj.Name != "Path" {
				info.VisibleObjects = append(info.VisibleObjects, ObjectInfo{
					Element:         &mapObj,
					Position:        currentPosInt,
					Distance:        dist,
					Width:           1.0, // largeur par default temporaire
					VisibleThrought: mapObj.VisibleThrough,
				})
			}

			agentAtPos, err := e.GetAgentAt(currentPosInt)
			// A définir selon la représentation de l'abscence d'obj
			if err == nil {

				info.VisibleAgents = append(info.VisibleAgents, AgentInfo{
					Agent:     agentAtPos,
					TypeAgent: GetAgentType(agentAtPos),
					Position:  agentAtPos.Position(),
					Distance:  dist,
					Width:     1.0, // largeur par default temporaire
				})
			}
		}
	}
	return
}

// Percept les objets et agents en prenant en compte que des objets peuvents obstruer le champ de vision
func (e *Environment) GetInfoInSight_Opacity(pos PositionFloat, viewDistance int, directionAngle float64, angleView float64) (info PerceptionInfo) {
	infoTemp := e.GetInfoInSight_NoOpacity(pos, viewDistance, directionAngle, angleView)

	var combined []CombinedInfo

	// Ajouter les agents
	for _, agent := range infoTemp.VisibleAgents {
		combined = append(combined, CombinedInfo{
			Type:     "Agent",
			Distance: agent.Distance,
			Width:    agent.Width,
			Position: agent.Position,
			Agent:    &agent,
			Object:   nil,
		})
	}

	// Ajouter les objets
	for _, object := range infoTemp.VisibleObjects {
		combined = append(combined, CombinedInfo{
			Type:     "Object",
			Distance: object.Distance,
			Width:    object.Width,
			Position: PositionFloat{float64(object.Position.X), float64(object.Position.Y)},
			Agent:    nil,
			Object:   &object,
		})
	}

	// Trier la liste fusionnée par distance
	sort.Slice(combined, func(i, j int) bool {
		return combined[i].Distance < combined[j].Distance
	})

	// Obj perception info trié
	for _, elem := range combined {
		if elem.Type == "Agent" {
			info.VisibleAgents = append(info.VisibleAgents, *elem.Agent)
		} else {
			info.VisibleObjects = append(info.VisibleObjects, *elem.Object)
		}
	}

	// - Parcourir les objets selon la distance

	for _, combinedInfoCur := range combined {
		isVisibleThrought := false
		if combinedInfoCur.Type == "Object" {
			isVisibleThrought = combinedInfoCur.Object.VisibleThrought
		}

		// - Si on ne peut pas voir au travers de l'objet
		if !isVisibleThrought {

			// Calculer l'angle entre l'origine et la cible
			dx := float64(combinedInfoCur.Position.X - pos.X)
			dy := float64(combinedInfoCur.Position.Y - pos.Y)
			angleToTarget := math.Atan2(dy, dx)

			// valeur de l'angle mort
			blindAngle := math.Atan2(combinedInfoCur.Distance, combinedInfoCur.Width)

			perceptionBlindSpot := e.GetInfoInSight_NoOpacity(pos, viewDistance, angleToTarget, blindAngle)

			// - On parcours tous les agents plus loin que l'elem courrant et dans l'angle mort
			for _, agt := range perceptionBlindSpot.VisibleAgents {
				index := slices.Index(info.VisibleAgents, agt)
				// Suppression des agents
				if index != -1 && agt.Position != combinedInfoCur.Position && agt.Distance > combinedInfoCur.Distance {
					info.VisibleAgents = slices.Delete(info.VisibleAgents, index, index+1)
				}
			}

			// Pareil pour obj
			for _, obj := range perceptionBlindSpot.VisibleObjects {
				index := indexObjectInfo(info.VisibleObjects, obj) // Valide tant qu'il n'y a qu'un objet par case
				posFloatTemp := PositionFloat{float64(obj.Position.X), float64(obj.Position.Y)}

				if index != -1 && posFloatTemp != combinedInfoCur.Position && obj.Distance > combinedInfoCur.Distance {
					info.VisibleObjects = slices.Delete(info.VisibleObjects, index, index+1)
				}
			}
		}
	}

	return
}

// ----------- Fonctions utilitaires de l'environnement -----------

func (e *Environment) GetAgentAt(pos PositionInt) (agt Agent, err error) {
	for _, agent := range e.ListAgents {
		if int(agent.Position().X) == pos.X && int(agent.Position().Y) == pos.Y {
			// On suppose un seul agent par position
			return agent, nil
		}
	}
	return agt, fmt.Errorf("pas d'agent à la position")
}

// Heuristique : distance euclidienne entre les 2 positions
func (m *Environment) Heuristic(a, b PositionFloat) float64 {
	return math.Sqrt(float64((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)))
}

// Renvoie true si la position est valide sinon false
// Vérifier si une position est dans les limites de la carte
func (e *Environment) IsValidPosition(pos PositionFloat) bool {

	return pos.X >= 0 &&
		pos.Y >= 0 &&
		pos.X < float64(e.Map.getMaxWidth()) &&
		pos.Y < float64(e.Map.getMaxHeight())
}

// GetAdjacentPositions retourne les positions adjacentes accessibles.
func (e *Environment) GetAdjacentPositions(pos PositionInt) []PositionInt {
	directions := []PositionInt{
		{X: -1, Y: 0}, // Gauche
		{X: 1, Y: 0},  // Droite
		{X: 0, Y: -1}, // Haut
		{X: 0, Y: 1},  // Bas
	}

	var adjacent []PositionInt
	for _, dir := range directions {
		newPos := PositionInt{X: pos.X + dir.X, Y: pos.Y + dir.Y}

		if e.IsPositionAccessible(PositionFloat{float64(newPos.X), float64(newPos.Y)}) {
			adjacent = append(adjacent, newPos)
		}
	}
	return adjacent
}

// vérifier si la position est valide et atteignable
// Sans savoir s'il y a des agents dessus
// Juste l'environnement de background
func (env *Environment) IsPositionAccessible(p PositionFloat) bool {

	if !env.IsValidPosition(p) {
		return false
	}

	elementType, exists := elementProperties[env.Map.Grille[int(p.Y)][int(p.X)]]

	// Dans la map et si c'est un obstacle
	if !exists || !elementType.IsPassable {
		return false
	}

	// Si disponible
	return true

}

func (env *Environment) IsPositionInCage(p PositionFloat) bool {

	if env.Map.Grille[int(p.Y)][int(p.X)] == Grass || env.Map.Grille[int(p.Y)][int(p.X)] == Cage {
		return true
	}

	return false
}
