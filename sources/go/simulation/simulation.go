package simulation

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"

	//"log"
	"time"
)

const Vitesse = 200 // Temps d'attente en milliseconde entre chaque action des agents + spawn visiteurs

// Création de la structure de simulation
type Simu struct {
	env         Environment
	agents      []Agent
	maxDuration time.Duration
	step        int // Stats
	counter     int
	vitesse     int
	lastExit    int
	maxVisitor  int
	syncChans   sync.Map
}

func NewSimulation(agts []Agent, maxStep int, maxDuration time.Duration, numberOfCage, mapWidth, mapHeight, exitWidth, cageWidth, cageHeight int, maxVisitor int, numberOfGarde int) *Simu {

	// Création du nouvelle environnement
	env := NewEnvironment(agts, numberOfCage, mapWidth, mapHeight, exitWidth, cageWidth, cageHeight, numberOfGarde)

	fmt.Println("Durée", maxDuration)

	newSimu := &Simu{}
	newSimu.env = *env
	newSimu.agents = env.ListAgents
	newSimu.maxDuration = maxDuration
	newSimu.step = 0
	newSimu.counter = 0
	newSimu.vitesse = 5
	newSimu.lastExit = 0
	newSimu.maxVisitor = maxVisitor
	fmt.Println("max visitor", maxVisitor)
	for _, agt := range newSimu.agents {
		newSimu.syncChans.Store(agt.Id(), agt.SyncChan())
	}
	newSimu.syncChans.Store("AjoutVisiteur", make(chan int))

	newSimu.env.syncChans = &newSimu.syncChans

	return newSimu
}

func (simu *Simu) Run() {
	start := time.Now()
	// Démarrage des agents
	for i := range simu.agents {
		simu.agents[i].Start(&simu.env)
	}
	fmt.Println("Nombre d'agents dans la simu : ", len(simu.agents))
	for _, agt := range simu.agents {
		// fmt.Println("Id de l'agents lancé : ", agt.Id())
		simu.goRoutineAgentManager(agt)
	}

	// Contexte pour gérer l'arrêt des goroutines
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Assurez-vous que le contexte est annulé à la fin

	// Ajouts des visiteurs
	go func() {
		for {
			select {
			case <-ctx.Done():
				// Arrêt demandé
				fmt.Println("Arrêt de l'ajout de nouveaux visiteurs")
				return
			default:
				// Ajout des nouveaux visiteurs
				simu.AddNewVisitors()
				time.Sleep(time.Second / time.Duration(simu.vitesse))
			}
		}
	}()

	EndSimuReal := false
	for time.Since(start) <= simu.maxDuration || EndSimuReal {
		simu.Log()   // Sauvegarde l'état courant de la simulation
		simu.Print() // Affiche l'état actuel
		time.Sleep(time.Second / time.Duration(simu.vitesse))

		EndSimu := false
		for _, agt := range simu.env.ListAgents {
			if agt.Type() == "Visiteur" {
				EndSimu = true
			}
		}

		if !EndSimu {
			EndSimuReal = true
			break
		}
	}

	cancel()

	fmt.Println("----------- FIN -----------")
	simu.EndSimulation()
}

func (simu *Simu) StopAgent(agentId string) {
	simu.syncChans.Delete(agentId)
}

func (simu *Simu) EndSimulation() {
	// Récolte les statistiques avant d'envoyer au front
	simu.env.EventStream <- map[string]interface{}{
		"type":              "end_simu",
		"nb_visiteur":       simu.counter,
		"nb_captures":       simu.env.Stats.nb_captures,
		"nb_endormissement": simu.env.Stats.nb_endormissement,
		"nb_fuites":         simu.env.Stats.nb_fuites,
		"nb_morts":          simu.env.Stats.nb_morts,
		"nb_ouvertures_int": simu.env.Stats.nb_ouvertures_int,
	}

	for _, agt := range simu.env.ListAgents {
		simu.env.StopAgent(agt.Id()) // Arrêter l'agent visiteur
		simu.env.ListAgents = removeAgentById(simu.env.ListAgents, agt.Id())
	}

	simu.env.ListAgents = []Agent{}
}

func (simu *Simu) AddNewVisitors() {
	exits := simu.env.GetExit()
	//fmt.Println(simu.env.Stats.nb_fuites, simu.env.Stats.nb_morts)
	if simu.env.Stats.nb_fuites <= 10 || simu.env.Stats.nb_morts < 0 {
		if len(exits) == 0 || simu.counter >= simu.maxVisitor {
			//fmt.Println("Aucune sortie disponible pour ajouter des visiteurs.")
			return
		}

		// Sélection aléatoire d'une sortie
		exitIndex := rand.Intn(len(exits))
		exit := exits[exitIndex]

		// Création d'un nouveau visiteur
		comp := rand.Float64()
		if comp < 0.1 { // % de Peureux
			visitor, _ := NewVisiteur(
				fmt.Sprintf("V%d", simu.counter+1), // ID unique basé sur le nombre d'agents
				&Peureux{},                         // Comportement
				"Peureux",
				false, // mort
				false, // fuit
				false, // panique
				PositionFloat{X: float64(exit.X), Y: float64(exit.Y)}, // Position actuelle (la sortie choisie)
				PositionFloat{X: 10, Y: 10},                           // Objectif (au choix ou calculé dynamiquement)
				[]PositionFloat{},                                     // Chemin initial (vide)
				5,                                                     // Vue
				5,                                                     // Vision
				1,                                                     // Vélocité
				PerceptionInfo{},                                      // Perceptions
				make(chan int),
			)

			simu.syncChans.Store(visitor.Id(), visitor.SyncChan())
			simu.counter++
			simu.lastExit = exitIndex
			// Ajouter le visiteur à la liste des agents

			simu.agents = append(simu.agents, visitor)
			simu.env.ListAgents = append(simu.env.ListAgents, visitor)
			visitor.Start(&simu.env)
			simu.goRoutineAgentManager(visitor)
			return
		}
		if comp < 0.3 { // % de Suiveurs (- % Peureux)
			visitor, _ := NewVisiteur(
				fmt.Sprintf("V%d", simu.counter+1), // ID unique basé sur le nombre d'agents
				&Suiveur{},                         // Comportement
				"Suiveur",
				false, // mort
				false, // fuit
				false, // panique
				PositionFloat{X: float64(exit.X), Y: float64(exit.Y)}, // Position actuelle (la sortie choisie)
				PositionFloat{X: 10, Y: 10},                           // Objectif (au choix ou calculé dynamiquement)
				[]PositionFloat{},                                     // Chemin initial (vide)
				5,                                                     // Vue
				5,                                                     // Vision
				1,                                                     // Vélocité
				PerceptionInfo{},                                      // Perceptions
				make(chan int),
			)

			simu.syncChans.Store(visitor.Id(), visitor.SyncChan())
			simu.counter++

			simu.lastExit = exitIndex
			// Ajouter le visiteur à la liste des agents
			simu.agents = append(simu.agents, visitor)
			simu.env.ListAgents = append(simu.env.ListAgents, visitor)
			visitor.Start(&simu.env)
			simu.goRoutineAgentManager(visitor)
			return
		}
		if comp < 0.5 && simu.counter != 0 { // % d'Enfants (- % Peureux - % Suiveur)
			exit = exits[simu.lastExit]
			visitor, _ := NewVisiteur(
				fmt.Sprintf("V%d", simu.counter+1), // ID unique basé sur le nombre d'agents
				&Enfant{},                          // Comportement
				"Enfant",
				false, // mort
				false, // fuit
				false, // panique
				PositionFloat{X: float64(exit.X), Y: float64(exit.Y)}, // Position actuelle (la sortie choisie)
				PositionFloat{X: 10, Y: 10},                           // Objectif (au choix ou calculé dynamiquement)
				[]PositionFloat{},                                     // Chemin initial (vide)
				5,                                                     // Vue
				5,                                                     // Vision
				1,                                                     // Vélocité
				PerceptionInfo{},                                      // Perceptions
				make(chan int),
			)

			simu.syncChans.Store(visitor.Id(), visitor.SyncChan())
			simu.counter++

			//fmt.Println("lastExit", simu.lastExit)
			//fmt.Println("Exit", exitIndex)
			// Ajouter le visiteur à la liste des agents
			simu.agents = append(simu.agents, visitor)
			simu.env.ListAgents = append(simu.env.ListAgents, visitor)
			//fmt.Println("Enfant")
			//fmt.Println(visitor.id)
			visitor.Start(&simu.env)
			simu.goRoutineAgentManager(visitor)
			return
		} else {
			visitor, _ := NewVisiteur(
				fmt.Sprintf("V%d", simu.counter+1), // ID unique basé sur le nombre d'agents
				&Basique{},                         // Comportement
				"Basique",
				false, // mort
				false, // fuit
				false, // panique
				PositionFloat{X: float64(exit.X), Y: float64(exit.Y)}, // Position actuelle (la sortie choisie)
				PositionFloat{X: 10, Y: 10},                           // Objectif (au choix ou calculé dynamiquement)
				[]PositionFloat{},                                     // Chemin initial (vide)
				5,                                                     // Vue
				5,                                                     // Vision
				1,                                                     // Vélocité
				PerceptionInfo{},                                      // Perceptions
				make(chan int),
			)

			simu.syncChans.Store(visitor.Id(), visitor.SyncChan())
			simu.counter++

			simu.lastExit = exitIndex
			// Ajouter le visiteur à la liste des agents
			simu.agents = append(simu.agents, visitor)
			simu.env.ListAgents = append(simu.env.ListAgents, visitor)
			visitor.Start(&simu.env)
			simu.goRoutineAgentManager(visitor)
			return
		}
	}
}

//log.Printf("Fin de la simulation [step: %d, in: %d, out: %d, π: %f]", simu.step, simu.env.in, simu.env.out, simu.env.PI())

func (simu *Simu) Print() {
}

func (simu *Simu) Log() {
}

func (simu *Simu) ProcessAction(action map[string]interface{}) bool {
	if action["type"] == "vitesse_back_change" {
		simu.vitesse = int(action["vitesse"].(float64))
		return true
	}

	return simu.env.ProcessAction(action)
}

func (sim *Simu) GetEventStream() chan map[string]interface{} {
	return sim.env.EventStream
}

func (simu *Simu) GetSimulationMap() map[string]interface{} {
	grid := simu.env.Map.Grille // Grille statique
	typeMapping := map[int]string{
		Path:         "Path",
		Wall:         "Wall",
		Cage:         "Cage",
		Exit:         "Exit",
		CageDoor:     "CageDoor",
		Grass:        "Grass",
		CageDoorOpen: "CageDoorOpen",
	}

	return map[string]interface{}{
		"width":       len(grid[0]),
		"height":      len(grid),
		"grid":        grid,
		"typeMapping": typeMapping,
	}
}

// Retourne l'état actuel des agents
func (simu *Simu) GetSimulationState() map[string]interface{} {
	animals := []map[string]interface{}{}
	visitors := []map[string]interface{}{}
	gardes := []map[string]interface{}{}

	// Parcourt les agents pour collecter leur état
	for _, agent := range simu.env.ListAgents {
		switch ag := agent.(type) {
		case *Visiteur:
			visitors = append(visitors, map[string]interface{}{
				"id":       ag.id,
				"x":        int(ag.Position().X),
				"panique":  ag.panique,
				"y":        int(ag.Position().Y),
				"objectif": ag.Objectif(),
				"enfant":   ag.enfant,
			})
		case *Animal:
			animals = append(animals, map[string]interface{}{
				"espece":     ag.Espece(),
				"id":         ag.ID,
				"x":          int(ag.Position().X),
				"y":          int(ag.Position().Y),
				"objectif":   ag.Objectif(),
				"isSleeping": ag.IsSleeping(),
				"meurtre":    ag.kill,
			})
		case *Garde:
			gardes = append(gardes, map[string]interface{}{
				"id":       ag.Id(),
				"x":        int(ag.Position().X),
				"y":        int(ag.Position().Y),
				"objectif": ag.Objectif(),
			})
		}

	}
	return map[string]interface{}{
		"animals":  animals,
		"visitors": visitors,
		"gardes":   gardes,
	}
}

// Permet de lancer le gestionnaire d'agent, qui va se charger de demander aux agents de
func (simu *Simu) goRoutineAgentManager(agentALancer Agent) {
	go func(agt Agent) {
		step := 0
		for {
			select {
			case <-agt.StopChan(): // Arrêt propre
				// log.Printf("Stopping agent %s", agt.Id())
				return
			default:
				step++
				c, ok := simu.syncChans.Load(agt.Id())
				if !ok {
					log.Printf("Agent %s channel not found", agt.Id())
					return
				}
				c.(chan int) <- step
				attente := addRandomPercentage(float64(simu.vitesse), 0.2)
				time.Sleep(time.Second / time.Duration(attente))
				<-c.(chan int)
			}
		}
	}(agentALancer)
}

// Donne une valeur random entre la valeur et la valeur + valeur * pourcent
func addRandomPercentage(valeur float64, pourcent float64) float64 {
	rand.Seed(time.Now().UnixNano())        // Initialiser le générateur de nombres aléatoires
	percentage := rand.Float64() * pourcent // Génère un nombre entre 0 et 0.2
	return valeur * (1 + percentage)
}
