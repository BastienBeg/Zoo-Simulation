package simulation

import (
	"container/heap"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
)

// Calcule si un point est dans le cône de vision (sans prendre en compte la distance)

func IsInVisionCone(origin PositionFloat, target PositionInt, directionAngle float64, angleView float64) bool {
	// Convertir l'angle de vue en radians
	angleViewRad := angleView * math.Pi / 180

	// Calculer l'angle entre l'origine et la cible
	dx := float64(target.X) - origin.X
	dy := float64(target.Y) - origin.Y
	angleToTarget := math.Atan2(dy, dx)

	// Calculer la différence d'angle entre la cible et la direction vers laquelle l'agent perçoit
	angleDiff := math.Abs(angleToTarget - directionAngle)
	if angleDiff > math.Pi {
		angleDiff = 2*math.Pi - angleDiff
	}

	// Si la distance en radiant entre la direction de perception et la cible rentre dans le cône
	// de perception alors on renvoie True
	return angleDiff <= angleViewRad/2
}

// Calcule de la distance entre deux points

// Faire gaffe à cast en float les positions
func Distance(p1, p2 PositionFloat) float64 {
	dx := float64(p2.X - p1.X)
	dy := float64(p2.Y - p1.Y)
	// Pythagore
	return math.Sqrt(dx*dx + dy*dy)
}

// Renvoie la taille de la file de priorité
func (pq PriorityQueue) Len() int {
	return len(pq)
}

// Méthode de la file de priorité
// pour savoir si le coût total de prendre un chemin est plus petit qu'un autre
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].FCost < pq[j].FCost
}

// Faire un échange dans la file de priorité
// Change les noeud dans la file et met à jour leur index
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].Index = i
	pq[j].Index = j
}

// Pousse un noeud dans la file de priorité
// peut pousser n'importe quoi
func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)           // Longeur de la file
	node := x.(*PathNode)   // Dit que c'est un Noeud pour le passage
	node.Index = n          // met l'index dans la file
	*pq = append(*pq, node) // ajoute le noeud
}

// Enlève un noeud de la file de priorité
func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	node := old[n-1]   // récupère le dernier noeud
	old[n-1] = nil     // Enleve l'ancien dernier noeud, evite fuite mémoire
	node.Index = -1    // pour la sécurité
	*pq = old[0 : n-1] // copie que la
	return node        // Retourne le dernier
}

// MoveTowardsTarget déplace une position 2D vers une liste de cibles.
// étant les obejctifs du A star.
// en respectant une distance maximale par appel.
func MoveTowardsTarget(agt Agent, distparcours float64, env *Environment) {

	// Si aucun objectif, on reste où on est
	if len(agt.Chemin()) == 0 {
		return
	}

	// Objectif actuel
	target := agt.Chemin()[0]

	// Calcul de la distance à l'objectif
	distance := Distance(target, agt.Position())

	// Verifie s'il va atteindre L'objectif !
	if distance <= distparcours {

		conflictReq := ConflictMovementRequest{
			Agent:    agt,
			TargetX:  target.X,
			TargetY:  target.Y,
			CurrentX: agt.Position().X,
			CurrentY: agt.Position().Y,
			Result:   make(chan bool),
		}
		env.ConflMoovementtManager <- conflictReq

		if !(<-conflictReq.Result) {
			//fmt.Printf("Agent %s : Conflit détecté pour la position %.1f, %.1f\n", agt.Id(), target.X, target.Y)
			return
		}
		if len(agt.Chemin()) <= 1 {
			return
		}

		NextChemin(agt) // met à jour la target !
		target = agt.Chemin()[0]

		// Mis à jour de la distance de parcours
		distrestante := distparcours - distance

		// Appel récursif pour continuer le déplacement si nécessaire
		MoveTowardsTarget(agt, distrestante, env)
		return
	}

	// Direction de l'objectif
	dx := (target.X - agt.Position().X) / distance
	dy := (target.Y - agt.Position().Y) / distance

	// nouvelle position
	newPosition := PositionFloat{
		X: agt.Position().X + dx*distparcours,
		Y: agt.Position().Y + dy*distparcours,
	}
	conflictReq := ConflictMovementRequest{
		Agent:    agt,
		TargetX:  newPosition.X,
		TargetY:  newPosition.Y,
		CurrentX: agt.Position().X,
		CurrentY: agt.Position().Y,
		Result:   make(chan bool),
	}
	env.ConflMoovementtManager <- conflictReq

	if !<-conflictReq.Result {
		// fmt.Printf("Agent %s : Conflit détecté pour la position %.1f, %.1f, %d\n", agt.Id(), newPosition.X, newPosition.Y, env.Map.Grille[int(newPosition.Y)][int(newPosition.X)])
		//return
	} else {
		agt.SetPosition(newPosition)
	}

}

// Fonction pour trouver l'indice d'un objetinfo parmis une liste
func indexObjectInfo(objects []ObjectInfo, target ObjectInfo) int {
	for i, obj := range objects {
		if obj.Position.X == target.Position.X && obj.Position.Y == target.Position.Y { // Sous hypothèse qu'il n'y a qu'un objet par position sur la map
			return i
		}
	}
	return -1
}

// Fonction pour renvoyer l'animal le plus proche en fonction des percepts
func GetNearestAnimal(percepts PerceptionInfo) (animal *AgentInfo, err error) {
	for _, agentInfo := range percepts.VisibleAgents {
		// Vérifiez si l'agent est un animal
		if agentInfo.TypeAgent == "Animal" {
			// VisibleAgents est classé par distance croissante donc le premier trouvé est le plus proche
			return &agentInfo, nil
		}
	}
	return nil, errors.New("aucun animal trouvé dans les perceptions")
}

// Fonction pour renvoyer le visiteur le plus proche en fonction des percepts
func GetNearestVisiteur(percepts PerceptionInfo) (visiteur *AgentInfo, err error) {
	for _, agentInfo := range percepts.VisibleAgents {
		// Vérifiez si l'agent est un animal
		if agentInfo.TypeAgent == "Visiteur" {
			// VisibleAgents est classé par distance croissante donc le premier trouvé est le plus proche
			return &agentInfo, nil
		}
	}
	return nil, errors.New("aucun visiteur trouvé dans les perceptions")
}

// Renvoie en string le type d'un agent
func GetAgentType(agent Agent) string {
	switch agent.(type) {
	case *Animal:
		return "Animal"
	case *Visiteur:
		return "Visiteur"
	//case *Garde:
	//	return "Garde"
	default:
		return "Inconnu"
	}
}

// Permet de renvoyer une case de chemin aléatoire sur la carte, test nb case avant de renvoyer la pos initial de l'agent pour qu'il ne bouge pas
func GetRandomObjectif(m *Map, posInitial PositionFloat, nbEssai int) PositionFloat {
	for i := 0; i < nbEssai; i++ {
		xval := float64(rand.IntN(m.getMaxWidth()))
		yval := float64(rand.IntN(m.getMaxHeight()))
		objPosible := PositionFloat{xval, yval}
		if m.GetMapPos(PositionFloatToInt(objPosible)).Name == "Path" {
			return objPosible
		}
	}
	return posInitial
}

// Permet de renvoyer une case de chemin aléatoire sur la carte, test nb case avant de renvoyer la pos initial de l'agent pour qu'il ne bouge pas
func GetIntelligentObjectif(a *Animal, m *Map, nbEssai int) PositionFloat {

	// Récupérer la dernière cage visité
	// err est non nil s'il n'y a pas de cage
	lastCage := a.lastCage

	// Position a echapper
	var posToEscape PositionFloat

	// Loin de notre position actuelle
	if lastCage.ID != -1 { // pas de cage visité pour l'instant !
		posToEscape = a.Position()
	} else { // Sinon loin de la dernière porte ouverte
		posToEscape = PositionIntToFloat(lastCage.Door[0].Position)
	}

	// Fait pleins d'essais
	for i := 0; i < nbEssai; i++ {
		xval := float64(rand.IntN(m.getMaxWidth()))
		yval := float64(rand.IntN(m.getMaxHeight()))
		objPosible := PositionFloat{xval, yval}
		if m.GetMapPos(PositionFloatToInt(objPosible)).Name == "Path" && Distance(objPosible, posToEscape) > IntDep {
			// Si assez loin de la position a fuir on y va
			return objPosible
		}
	}
	return a.Position()
}

// Permet de prendre une case random dans la cage
func RandomMoveCage(plan *Map, posInitial PositionFloat, percepts PerceptionInfo) PositionInt {
	listPosPossible := []PositionInt{}
	posInitialInt := PositionInt{int(posInitial.X), int(posInitial.Y)}
	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			posPossible := PositionInt{posInitialInt.X + i, posInitialInt.Y + j}

			caseOccupe := false
			for _, agtInfo := range percepts.VisibleAgents {
				if agtInfo.Position == posInitial {
					caseOccupe = true
				}
			}

			if plan.GetMapPos(posPossible).Name == "Grass" && !caseOccupe {
				listPosPossible = append(listPosPossible, posPossible)
			}
		}
	}
	if len(listPosPossible) <= 0 {
		return posInitialInt
	} else {
		indiceRandom := rand.IntN(len(listPosPossible))
		return listPosPossible[indiceRandom]
	}

}

// Fonction pour avoir le prochain chemin
func NextChemin(a Agent) {
	a.SetChemin(a.Chemin()[1:])
}

func removeAgentById(agents []Agent, id string) []Agent {

	for i, agent := range agents {
		if agent.Id() == id {
			return append(agents[:i], agents[i+1:]...)
		}
	}
	//time.Sleep(time.Minute)
	return agents
}

func PositionFloatToInt(pos PositionFloat) (PosCase PositionInt) {
	//Map en int, agents en float, encadrement de la position de l'agen
	PosCase.X = int(pos.X)
	PosCase.Y = int(pos.Y)
	return PosCase
}

func PositionIntToFloat(pos PositionInt) (PosCase PositionFloat) {
	//Map en int, agents en float, encadrement de la position de l'agen
	PosCase.X = float64(pos.X)
	PosCase.Y = float64(pos.Y)
	return PosCase
}

func CheckCollision(plan *Map, pos PositionFloat, percept PerceptionInfo, doorObj bool) bool {

	//regarde si la case objectif est accessible, au niveau du background
	PositionCase := PositionFloatToInt(pos)

	if !plan.IsPositionAccessible(pos, doorObj) {
		return true
	}

	// Vérifie s'il n'y a pas un agent a cette position
	// Qui sont visibles donc là ou il va
	for _, agent := range percept.VisibleAgents {
		if PositionFloatToInt(agent.Position) == PositionCase {
			return true
		}
	}

	return false
}

func NewRandomObjectif(plan *Map) PositionFloat {
	h := plan.getMaxHeight()
	w := plan.getMaxWidth()
	var pos PositionFloat
	pos.X = float64(rand.IntN(h))
	pos.Y = float64(rand.IntN(w))
	for {
		if !plan.IsPositionAccessible(pos, false) || plan.IsPositionInCage(pos) { // choisir un nouvel objectif si inaccessible ou dans une cage
			pos.X = float64(rand.IntN(h))
			pos.Y = float64(rand.IntN(w))
		} else {
			break
		}
	}
	return pos
}

func SubtractPositions(p1, p2 PositionFloat) PositionFloat {
	return PositionFloat{
		X: p1.X - p2.X,
		Y: p1.Y - p2.Y,
	}
}

func AddPositions(p1, p2 PositionFloat) PositionFloat {
	return PositionFloat{
		X: p1.X + p2.X,
		Y: p1.Y + p2.Y,
	}
}

func MultiplyPositions(p1 PositionFloat, factor float64) PositionFloat {
	return PositionFloat{
		X: p1.X * factor,
		Y: p1.Y * factor,
	}
}

func IsCageDoorInVision(percepts PerceptionInfo, cage CageData) bool {
	if len(cage.Door) > 0 {
		for _, obj := range percepts.VisibleObjects {
			for _, door := range cage.Door {
				if door.Position == obj.Position {
					return true
				}
			}
		}
	}
	return false
}

func (plan *Map) IsPositionInCage(p PositionFloat) bool {

	if plan.Grille[int(p.Y)][int(p.X)] == Grass || plan.Grille[int(p.Y)][int(p.X)] == Cage {
		return true
	}

	return false
}

func (plan *Map) CageWithID(ind int) (cage CageData, err error) {

	for _, cage := range plan.Cages {
		if ind == cage.ID {
			return *cage, nil
		}
	}
	return CageData{}, errors.New("pas de cage pour cet id")
}

func (plan *Map) IsValidPosition(pos PositionFloat) bool {

	return pos.X >= 0 &&
		pos.Y >= 0 &&
		pos.X < float64(plan.getMaxWidth()) &&
		pos.Y < float64(plan.getMaxHeight())
}

func (plan *Map) IsPositionAccessible(p PositionFloat, doorObj bool) bool {

	if !plan.IsValidPosition(p) {
		return false
	}

	elementType, exists := elementProperties[plan.Grille[int(p.Y)][int(p.X)]]

	if !exists || (!elementType.IsPassable && !doorObj) || (doorObj && !elementType.IsPassable && elementType.Name != "CageDoor") {
		return false
	}

	// Si disponible
	return true

}

// Heuristique : distance euclidienne entre les 2 positions
func Heuristic(a, b PositionFloat) float64 {
	return math.Sqrt(float64((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)))
}

func ReconstructPath(node *PathNode) []PositionFloat {

	path := []PositionFloat{}
	// Ne prend pas les noeuds nuls ou les noeud sans parent qui est la position actuelle de l'agent
	for node != nil && node.Parent != nil {
		path = append([]PositionFloat{node.Position}, path...) // en mode pilec
		node = node.Parent
	}

	return path
}

func AStar(plan *Map, percept PerceptionInfo, start, goal PositionFloat, doorObj bool) []PositionFloat {

	// Calculer uniquement le début du chemin

	if goal == (PositionFloat{-1, -1}) {
		return []PositionFloat{}
	}

	maxdepth := DepthAStar

	// Vérifier que la position de départ et d'arrivée sont valides et atteignables
	// Dit qu'on peut avoir des objectifs avec des agents dedans, et que selon la connaissance
	// du monde de l'animal
	if !plan.IsPositionAccessible(start, doorObj) || !plan.IsPositionAccessible(goal, doorObj) {
		return nil // Pas de chemin possible
	}

	// Initialiser la file de priorité
	openSet := &PriorityQueue{}

	// tas pour faire
	heap.Init(openSet)

	// Initialise le noeud de départ
	startNode := &PathNode{
		Position: start,
		GCost:    0,                      // Coût du départ à lui-même
		FCost:    Heuristic(start, goal), // Heuristique de départ
		Parent:   nil,                    // Pas de parent pour le nœud de départ
	}

	// Pousse le noeud dans la liste de priorité
	heap.Push(openSet, startNode)

	// Dictionnaire pour garder les coûts des nœuds
	// Avec leur position
	costs := make(map[PositionFloat]float64)
	costs[start] = 0

	// Ensemble des nœuds visités
	closedSet := make(map[PositionFloat]bool)

	// Boucle d'exploration
	for openSet.Len() > 0 {

		// Extraire le nœud avec le plus faible coût
		current := heap.Pop(openSet).(*PathNode)

		// Si on atteint l'objectif, reconstruire le chemin ou plus que le depth voulus
		if PositionFloatToInt(current.Position) == PositionFloatToInt(goal) || current.GCost >= float64(maxdepth) {
			return ReconstructPath(current)
		}

		// Ajouter le nœud courant au closedSet
		// Il est visité
		closedSet[current.Position] = true

		// Explorer les voisins du nœud courant
		for _, dir := range []PositionFloat{{0, 1}, {1, 0}, {0, -1}, {-1, 0}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {

			// Test des diagonales
			if dir.X == 1 || dir.X == -1 && dir.Y == 1 || dir.Y == -1 {
				// test si les 2 neighborPos sont disponibles sinon rejette
				neighborPos1 := PositionFloat{
					X: current.Position.X + dir.X,
					Y: current.Position.Y,
				}

				neighborPos2 := PositionFloat{
					X: current.Position.X,
					Y: current.Position.Y + dir.Y,
				}

				if !plan.IsPositionAccessible(neighborPos1, doorObj) || !plan.IsPositionAccessible(neighborPos2, doorObj) {
					continue
				}

			}

			neighborPos := PositionFloat{
				X: current.Position.X + dir.X,
				Y: current.Position.Y + dir.Y,
			}

			// Vérifier si le voisin est valide et atteignable
			// Cette fois ne peut pas passer à travers les agents
			// donc checkcollision
			if CheckCollision(plan, neighborPos, percept, doorObj) || closedSet[neighborPos] {
				continue // Alors on passe au suivant
			}

			// Calculer le coût pour atteindre ce voisin, au total
			tentativeGCost := current.GCost + 1 // Chaque mouvement coûte 1 ici

			// Si le voisin est déjà dans openSet avec un coût supérieur, on met à jour
			// ou si il n'existe pas encore
			if tentativeGCost < costs[neighborPos] || costs[neighborPos] == 0 {
				costs[neighborPos] = tentativeGCost
				neighborNode := &PathNode{
					Position: neighborPos,
					GCost:    tentativeGCost,
					HCost:    Heuristic(neighborPos, goal),
					FCost:    tentativeGCost + Heuristic(neighborPos, goal),
					Parent:   current,
				}
				heap.Push(openSet, neighborNode)
				// Retrier le openset
			}

		}
	}

	// Si aucun chemin n'est trouvé
	return nil
}

func (plan *Map) CageDoorAtPos(pos PositionInt) (cage CageData, err error) {

	for _, cage := range plan.Cages {
		if cage.Door[0].Position.X == pos.X && cage.Door[0].Position.Y == pos.Y {

			// // Dit que la cage est ouverte
			// plan.Grille[pos.Y][pos.X] = CageDoorOpen

			// Porte non vérouillé
			cage.Door[0].IsLocked.Islockable = false
			return *cage, nil
		}
	}
	// Pas de cage a cette emplacement
	return CageData{ID: -1}, errors.New("pas de cage")
}

func GetParentID(id string) (string, error) {
	// Vérifier que l'ID a au moins 2 caractères
	if len(id) < 2 {
		return "", fmt.Errorf("ID invalide")
	}

	// Séparer le préfixe et la partie numérique
	prefix := id[:1]
	number := id[1:]

	// Convertir la partie numérique en entier
	num, err := strconv.Atoi(number)
	if err != nil {
		return "", fmt.Errorf("partie numérique invalide : %s", number)
	}

	// Vérifier que le numéro est valide pour un parent
	if num <= 1 {
		return "", fmt.Errorf("pas de parent disponible pour l'ID : %s", id)
	}

	// Calculer le parent
	parent := fmt.Sprintf("%s%d", prefix, num-1)
	return parent, nil
}
