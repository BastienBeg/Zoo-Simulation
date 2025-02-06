package simulation

type TypeVisiteur int

/*
const (
	Curieux TypeVisiteur = iota
	Craintif
	Suiveur
	Chaotique
)*/

type Visiteur struct {
	id               string
	comportementV    Comportement
	comportementType string
	enfant           bool
	mort             bool
	fuit             bool
	panique          bool
	positionVisiteur PositionFloat
	objectif         PositionFloat
	chemin           []PositionFloat
	distanceVue      int
	champDeVision    float64
	velocite         float64
	percepts         PerceptionInfo
	nextAction       Decision
	plan             Map
	parent           string
	syncChanel       chan int
	stopChan         chan struct{}
}

type Decision int

const (
	MoveObjectif Decision = iota
	Sortir
	Rien
)

func (a *Visiteur) Type() string {
	return "Visiteur"
}

func (a *Visiteur) SetPlan(planDebutSimu Map) {
	a.plan = planDebutSimu
}

func (v *Visiteur) Id() string {
	return v.id
}

func (v *Visiteur) Position() PositionFloat {
	return v.positionVisiteur
}

func (v *Visiteur) SetPosition(pos PositionFloat) {
	v.positionVisiteur = pos
}

func (v *Visiteur) Objectif() PositionFloat {
	return v.objectif
}

func (v *Visiteur) SetObjectif(obj PositionFloat) {
	v.objectif = obj
}

func (v *Visiteur) Chemin() []PositionFloat {
	return v.chemin
}

func (v *Visiteur) SetChemin(chemin []PositionFloat) {
	v.chemin = chemin
}

func (v *Visiteur) Velocite() float64 {
	return v.velocite
}

func (v *Visiteur) SetVelocite(velocite float64) {
	v.velocite = velocite
}

func (v *Visiteur) NextAction() Decision {
	return v.nextAction
}

func (v *Visiteur) SetNextAction(next Decision) {
	v.nextAction = next
}

func (a *Visiteur) Plan() *Map {
	return &a.plan
}

func (v *Visiteur) Panique() bool {
	return v.panique
}

func (v *Visiteur) StopChan() chan struct{} {
	return v.stopChan
}

func NewVisiteur(id string,
	comp Comportement,
	compT string,
	mort bool,
	fuit bool,
	panique bool,
	pos PositionFloat,
	obj PositionFloat,
	chemin []PositionFloat,
	vue int,
	vision float64,
	vel float64,
	percepts PerceptionInfo,
	newSyncChanel chan int,
) (ptr *Visiteur, err error) {

	temp_visiteur := &Visiteur{id,
		comp,
		compT,
		false,
		mort,
		fuit,
		panique,
		pos,
		obj,
		chemin,
		vue,
		vision,
		vel,
		percepts,
		0,
		Map{MaxWidth: -1, MaxHeight: -1},
		"V1",
		newSyncChanel,
		make(chan struct{}),
	}
	switch compT {
	case "Peureux":
		temp_visiteur.comportementV = &Peureux{temp_visiteur}
	case "Suiveur":
		temp_visiteur.comportementV = &Suiveur{temp_visiteur}
	case "Basique":
		temp_visiteur.comportementV = &Basique{temp_visiteur}
	case "Enfant":
		temp_visiteur.comportementV = &Enfant{temp_visiteur}
		temp_visiteur.parent, _ = GetParentID(id)
		temp_visiteur.enfant = true
	}
	return temp_visiteur, nil

}

func (v *Visiteur) SyncChan() chan int {
	return v.syncChanel
}

func (v *Visiteur) Pos() PositionFloat {
	return v.positionVisiteur
}

func (a *Visiteur) Percepts() PerceptionInfo {
	return a.percepts
}

func (v *Visiteur) Percept(env *Environment) {

	if (v.Plan().getMaxHeight() == -1) && (v.Plan().getMaxWidth() == -1) {
		v.SetPlan(*env.Map) // on ne donne pas le pointeur mais bien une copie du premier instant
	}
	// Collecte des informations sur l'environnement
	v.percepts = env.GetInfoInSight_Opacity(v.positionVisiteur, v.distanceVue, 360., v.champDeVision)
}

func (v *Visiteur) Deliberate(env *Environment) {
	v.comportementV.DeliberateComp()
	//fmt.Printf("Visiteur %s délibère...\n", v.id)
}

type Basique struct {
	Parent *Visiteur
}

type Peureux struct {
	Parent *Visiteur
}

type Suiveur struct {
	Parent *Visiteur
}

type Enfant struct {
	Parent *Visiteur
}

func (c *Basique) DeliberateComp() {
	// Prise de décision basée sur les perceptions (exemple simple)
	//fmt.Println("TEST Basique")
	if !c.Parent.panique { // panique s'il voit un animal libre
		for _, agent := range c.Parent.percepts.VisibleAgents {
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {
					c.Parent.panique = true
				}
			}
			if agent.TypeAgent == "Visiteur" {
				visiteur := agent.Agent.(*Visiteur)
				if visiteur.panique {
					c.Parent.panique = true
				}
			}
		}
	}
	if !c.Parent.panique { // si c'est juste un visiteur chill, il se promène
		if PositionFloatToInt(c.Parent.Position()) == PositionFloatToInt(c.Parent.Objectif()) || len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	} else { // s'il panique
		objet := c.Parent.plan.GetMapPos(PositionFloatToInt(c.Parent.Position()))
		if objet.Name == "Exit" { // il voit une sortie
			c.Parent.nextAction = Sortir
			return
		}
		for _, agent := range c.Parent.percepts.VisibleAgents { // si un animal est proche
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {

					//fmt.Println("je vois un animal libre")
					//fmt.Println("Position animal libre", animal.Position())
					//fmt.Println("Ma position", c.Parent.Position())

					animalproche, err := GetNearestAnimal(c.Parent.percepts)
					if err != nil {
						posAnimal := animalproche.Position

						vect := SubtractPositions(c.Parent.Position(), posAnimal)
						dist_essais := c.Parent.Velocite()
						var objectif PositionFloat
					Loop: //
						for i := dist_essais; i > 0; i-- {
							objectif = SubtractPositions(c.Parent.Position(), MultiplyPositions(vect, -i))
							if c.Parent.plan.IsPositionAccessible(objectif, false) {
								//fmt.Println("on a un beau objectif", objectif)
								c.Parent.SetObjectif(objectif)
								break Loop

							}
						}
						c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
						c.Parent.SetNextAction(MoveObjectif)
						return
					}
				}

			}
		} // pas d'animal
		for _, objet := range c.Parent.percepts.VisibleObjects {
			if objet.Element.Name == "Exit" { // il voit une sortie
				if objet.Position == PositionFloatToInt(c.Parent.Position()) { // S'il est sur la sortie, il sort
					c.Parent.nextAction = Sortir
					return
				}
				c.Parent.SetObjectif(PositionIntToFloat(objet.Position))
				c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.Percepts(), c.Parent.Position(), c.Parent.Objectif(), false))
				c.Parent.SetNextAction(MoveObjectif) // il se dirige vers la sortie vue
				return
			}
		}
		if PositionFloatToInt(c.Parent.Position()) == PositionFloatToInt(c.Parent.Objectif()) || len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	}

}

func (c *Peureux) DeliberateComp() {
	// Prise de décision basée sur les perceptions (exemple simple)
	//fmt.Println("TEST Peureux")
	if !c.Parent.panique { // panique s'il voit un animal libre
		for _, agent := range c.Parent.percepts.VisibleAgents {
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {
					c.Parent.panique = true
				}
			}
			if agent.TypeAgent == "Visiteur" {
				visiteur := agent.Agent.(*Visiteur)
				if visiteur.panique {
					c.Parent.panique = true
				}
			}
		}
	}
	if !c.Parent.panique { // si c'est juste un visiteur chill, il se promène
		if PositionFloatToInt(c.Parent.Position()) == PositionFloatToInt(c.Parent.Objectif()) || len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	} else { // s'il panique
		objet := c.Parent.plan.GetMapPos(PositionFloatToInt(c.Parent.Position()))
		if objet.Name == "Exit" { // il est sur une sortie
			c.Parent.nextAction = Sortir
			return
		}
		for _, agent := range c.Parent.percepts.VisibleAgents { // si un animal est proche
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {
					//c.Parent.SetObjectif(c.Parent.Position())
					//fmt.Println("Je suis paralysé par la peur")
					c.Parent.SetNextAction(Rien)
					return
				}

			}
		} // pas d'animal
		for _, objet := range c.Parent.percepts.VisibleObjects {
			if objet.Element.Name == "Exit" { // il voit une sortie
				if objet.Position == PositionFloatToInt(c.Parent.Position()) { // S'il est sur la sortie, il sort
					c.Parent.nextAction = Sortir
					return
				}
				c.Parent.SetObjectif(PositionIntToFloat(objet.Position))
				c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.Percepts(), c.Parent.Position(), c.Parent.Objectif(), false))
				c.Parent.SetNextAction(MoveObjectif) // il se dirige vers la sortie vue
				return
			}
		}
		if PositionFloatToInt(c.Parent.Position()) == PositionFloatToInt(c.Parent.Objectif()) || len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	}

}

func (c *Suiveur) DeliberateComp() {
	// Prise de décision basée sur les perceptions (exemple simple)
	//fmt.Println("TEST Suiveur")
	if !c.Parent.panique { // panique s'il voit un animal libre
		for _, agent := range c.Parent.percepts.VisibleAgents {
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {
					c.Parent.panique = true
				}
			}
			if agent.TypeAgent == "Visiteur" {
				visiteur := agent.Agent.(*Visiteur)
				if visiteur.panique {
					c.Parent.panique = true
				}
			}
		}
	}
	if !c.Parent.panique { // si c'est juste un visiteur chill, il se promène
		visiteur, _ := GetNearestVisiteur(c.Parent.Percepts())
		if visiteur != nil {
			visiteur_t := visiteur.Agent.(*Visiteur)
			if visiteur_t.comportementType != "Suiveur" && visiteur_t.comportementType != "Enfant" {
				objectif := visiteur.Position
				c.Parent.SetObjectif(objectif)
			}
		}

		if PositionFloatToInt(c.Parent.Position()) == PositionFloatToInt(c.Parent.Objectif()) || len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	} else { // s'il panique
		objet := c.Parent.plan.GetMapPos(PositionFloatToInt(c.Parent.Position()))
		if objet.Name == "Exit" { // il voit une sortie
			c.Parent.nextAction = Sortir
			return
		}
		for _, agent := range c.Parent.percepts.VisibleAgents { // si un animal est proche
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {

					//fmt.Println("je vois un animal libre")
					//fmt.Println("Position animal libre", animal.Position())
					//fmt.Println("Ma position", c.Parent.Position())

					animalproche, _ := GetNearestAnimal(c.Parent.percepts)

					posAnimal := animalproche.Position

					vect := SubtractPositions(c.Parent.Position(), posAnimal)
					dist_essais := c.Parent.Velocite()
					var objectif PositionFloat
				Loop: //
					for i := dist_essais; i > 0; i-- {
						objectif = SubtractPositions(c.Parent.Position(), MultiplyPositions(vect, -i))
						if c.Parent.plan.IsPositionAccessible(objectif, false) {
							//fmt.Println("on a un beau objectif", objectif)
							c.Parent.SetObjectif(objectif)
							break Loop

						}
					}
					c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
					c.Parent.SetNextAction(MoveObjectif)
					return
				}

			}
		} // pas d'animal
		for _, objet := range c.Parent.percepts.VisibleObjects {
			if objet.Element.Name == "Exit" { // il voit une sortie
				if objet.Position == PositionFloatToInt(c.Parent.Position()) { // S'il est sur la sortie, il sort
					c.Parent.nextAction = Sortir
					return
				}
				c.Parent.SetObjectif(PositionIntToFloat(objet.Position))
				c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.Percepts(), c.Parent.Position(), c.Parent.Objectif(), false))
				c.Parent.SetNextAction(MoveObjectif) // il se dirige vers la sortie vue
				return
			}
		}
		if PositionFloatToInt(c.Parent.Position()) == PositionFloatToInt(c.Parent.Objectif()) || len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	}

}

func (c *Enfant) DeliberateComp() {
	//fmt.Println("TEST Enfant")
	//fmt.Println(c.Parent.Id())
	//fmt.Println(c.Parent.parent)
	if !c.Parent.panique { // panique s'il voit un animal libre
		for _, agent := range c.Parent.percepts.VisibleAgents {
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {
					c.Parent.panique = true
				}
			}
			if agent.TypeAgent == "Visiteur" {
				visiteur := agent.Agent.(*Visiteur)
				if visiteur.panique {
					c.Parent.panique = true
				}
			}
		}
	}
	if !c.Parent.panique { // si c'est juste un visiteur chill, il se promène
		for _, agent := range c.Parent.percepts.VisibleAgents {
			if agent.TypeAgent == "Visiteur" {
				visiteur := agent.Agent.(*Visiteur)
				if visiteur.Id() == c.Parent.parent {
					objectif := visiteur.Objectif()
					c.Parent.SetObjectif(objectif)
				}
			}
		}
		if len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	} else { // s'il panique
		objet := c.Parent.plan.GetMapPos(PositionFloatToInt(c.Parent.Position()))
		if objet.Name == "Exit" { // il est sur une sortie
			c.Parent.nextAction = Sortir
			return
		}
		for _, agent := range c.Parent.percepts.VisibleAgents { // si un animal est proche
			if agent.TypeAgent == "Animal" {
				animal := agent.Agent.(*Animal)
				if animal.libre {

					//fmt.Println("je vois un animal libre")
					//fmt.Println("Position animal libre", animal.Position())
					//fmt.Println("Ma position", c.Parent.Position())

					animalproche, _ := GetNearestAnimal(c.Parent.percepts)

					posAnimal := animalproche.Position

					vect := SubtractPositions(c.Parent.Position(), posAnimal)
					dist_essais := c.Parent.Velocite()
					var objectif PositionFloat
				Loop: //
					for i := dist_essais; i > 0; i-- {
						objectif = SubtractPositions(c.Parent.Position(), MultiplyPositions(vect, -i))
						if c.Parent.plan.IsPositionAccessible(objectif, false) {
							//fmt.Println("on a un bel objectif", objectif)
							c.Parent.SetObjectif(objectif)
							break Loop

						}
					}
					c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
					c.Parent.SetNextAction(MoveObjectif)
					return
				}

			}

		} // pas d'animal
		for _, agent := range c.Parent.percepts.VisibleAgents {
			if agent.TypeAgent == "Visiteur" {
				visiteur := agent.Agent.(*Visiteur)
				if visiteur.Id() == c.Parent.parent {
					objectif := visiteur.Objectif()
					c.Parent.SetObjectif(objectif)
					c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
					if len(c.Parent.Chemin()) == 0 {
						c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
						c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
					}
					c.Parent.SetNextAction(MoveObjectif)
					return
				}
			} else {
				if agent.TypeAgent == "Garde" {
					garde := agent.Agent.(*Garde)
					objectif := garde.Position()
					c.Parent.SetObjectif(objectif)
				}
			}
		}
		if len(c.Parent.Chemin()) == 0 {
			c.Parent.SetObjectif(NewRandomObjectif(c.Parent.Plan()))
		}
		c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(MoveObjectif)
		return
	}

}

func (v *Visiteur) Act(env *Environment) {
	decision := v.NextAction()
	switch decision {
	case MoveObjectif:
		MoveTowardsTarget(v, float64(v.velocite), env)
	case Sortir:
		// fmt.Println("FUITE", v.Id())
		v.Sortir(env)
	case Rien:
		return

	}
}

func (comp *Basique) ActComp(env *Environment) {
	comp.Parent.Act(env)
}

func (comp *Basique) PerceptComp(env *Environment) {
	comp.Parent.Percept(env)
}

func (comp *Peureux) ActComp(env *Environment) {
	comp.Parent.Act(env)
}

func (comp *Peureux) PerceptComp(env *Environment) {
	comp.Parent.Percept(env)
}

func (comp *Suiveur) ActComp(env *Environment) {
	comp.Parent.Act(env)
}

func (comp *Suiveur) PerceptComp(env *Environment) {
	comp.Parent.Percept(env)
}

func (comp *Enfant) ActComp(env *Environment) {
	comp.Parent.Act(env)
}

func (comp *Enfant) PerceptComp(env *Environment) {
	comp.Parent.Percept(env)
}

func (v *Visiteur) Sortir(env *Environment) {
	conflictMoovReq := ConflictMovementRequest{
		Agent:    v,
		TargetX:  v.Position().X,
		TargetY:  v.Position().Y,
		CurrentX: v.Position().X,
		CurrentY: v.Position().Y,
		Option:   DestroyAgent,
		Result:   make(chan bool),
	}
	env.ConflMoovementtManager <- conflictMoovReq
	env.StopAgent(v.Id()) // Supprimer le canal
	env.ListAgents = removeAgentById(env.ListAgents, v.Id())
	env.Nbvisiteur--
	env.Stats.nb_fuites++

}

func (ag *Visiteur) Start(env *Environment) {
	go func() {
		var step int
		for {
			select {
			case step = <-ag.SyncChan(): // Synchronisation normale
				ag.Percept(env)
				ag.Deliberate(env)
				ag.Act(env)
				ag.SyncChan() <- step

			case <-ag.StopChan(): // Signal d'arrêt reçu
				// log.Printf("Stopping agent %s", ag.Id())
				return // Quitte la goroutine
			}
		}
	}()
}
