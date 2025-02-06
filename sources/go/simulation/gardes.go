package simulation

import (
	"fmt"
	"math/rand"
	"time"
)

// Constant de la porté des gardes pour endormir un animal
const porteTir = 3.

// liste des types de garde pour garder la possibilité d'en ajouter d'autres
type TypeGarde int

const (
	Classique TypeGarde = iota
)

// liste des actions réalisable par un garde
type ActionGarde int

const (
	GoCheminGarde ActionGarde = iota // Go chemin implique de move en suivant l'attribut chemin
	CaptureAnimal                    // se déplace sur la case du visiteur le plus proche (la dernière case de l'attribut chemin)
	PoseAnimalEnCage
	EnfermeEtReveilAnimal
	RapprocheAnimalDeSaCage
	TirSurAnimal
	Attendre
	Erreur
)

type Garde struct {
	id             string
	caractere      TypeGarde
	comportementG  Comportement
	positionGarde  PositionFloat
	objectif       PositionFloat
	urgence        bool
	animalcapture  *Animal
	posPoserAnimal PositionFloat
	distanceTir    float64
	percepts       PerceptionInfo
	distanceVision int
	plan           Map
	chemin         []PositionFloat
	nextAction     ActionGarde
	velocite       float64
	cible          *Animal
	syncChanel     chan int
	stopChan       chan struct{}
}

// Constructeur de la struct garde
func NewGarde(id string, carac TypeGarde, pos PositionFloat, vue int, vel float64, newSyncChanel chan int) (ptr *Garde, err error) { // rajouter string comp pour switch case
	temp_garde := &Garde{
		id:             id,
		caractere:      carac,
		comportementG:  nil,
		positionGarde:  pos,
		objectif:       PositionFloat{-1, -1},
		urgence:        false,
		animalcapture:  nil,
		distanceTir:    porteTir,
		distanceVision: vue,
		plan:           Map{MaxWidth: -1, MaxHeight: -1},
		velocite:       vel,
		cible:          nil,
		syncChanel:     newSyncChanel,
		stopChan:       make(chan struct{}),
	}
	temp_garde.comportementG = ComportementGardeClassique{temp_garde}
	return temp_garde, nil
}

func (g *Garde) StopChan() chan struct{} {
	return g.stopChan
}
func (g *Garde) SyncChan() chan int {
	return g.syncChanel
}

func (g *Garde) Type() string {
	return "Garde"
}

func (g *Garde) Id() string {
	return g.id
}

func (g *Garde) Caractere() TypeGarde {
	return g.caractere
}

func (g *Garde) ComportementG() Comportement {
	return g.comportementG
}

func (g *Garde) Position() PositionFloat {
	return g.positionGarde
}

func (g *Garde) SetPosition(newPos PositionFloat) {
	g.positionGarde = newPos
}

func (g *Garde) Objectif() PositionFloat {
	return g.objectif
}

func (g *Garde) SetObjectif(newObj PositionFloat) {
	g.objectif = newObj
}

func (g *Garde) Urgence() bool {
	return g.urgence
}

func (g *Garde) setUrgence(urg bool) {
	g.urgence = urg
}

func (g *Garde) AnimalCapture() *Animal {
	return g.animalcapture
}

func (g *Garde) SetAnimalCapture(newAnimalCapture *Animal) {
	g.animalcapture = newAnimalCapture
}

func (g *Garde) PosPoserAnimal() PositionFloat {
	return g.posPoserAnimal
}

func (g *Garde) SetPosPoserAnimal(newPosPoserAnimal PositionFloat) {
	g.posPoserAnimal = newPosPoserAnimal
}

func (g *Garde) DistanceTir() float64 {
	return g.distanceTir
}

func (g *Garde) Percepts() PerceptionInfo {
	return g.percepts
}

func (g *Garde) SetPercepts(percept PerceptionInfo) {
	g.percepts = percept
}

func (g *Garde) DistanceVision() int {
	return g.distanceVision
}

func (g *Garde) Plan() Map {
	return g.plan
}

func (g *Garde) setPlan(newPlan Map) {
	g.plan = newPlan
}

func (g *Garde) Chemin() []PositionFloat {
	return g.chemin
}

func (g *Garde) SetChemin(chemin []PositionFloat) {
	g.chemin = chemin
}

func (g *Garde) NextAction() ActionGarde {
	return g.nextAction
}

func (g *Garde) SetNextAction(action ActionGarde) {
	g.nextAction = action
}

func (g *Garde) Velocite() float64 {
	return g.velocite
}

func (g *Garde) SetVelocite(newVel float64) {
	g.velocite = newVel
}

func (g *Garde) Cible() *Animal {
	return g.cible
}

func (g *Garde) SetCible(animalCible *Animal) {
	g.cible = animalCible
}

func (g *Garde) Percept(env *Environment) {
	// Collecte des informations sur l'environnement
	g.ComportementG().PerceptComp(env)
	// fmt.Printf("Garde %s perçoit\n", g.Id())
}

func (g *Garde) Deliberate(env *Environment) {
	// Prise de décision basée sur les perceptions (exemple simple)
	g.ComportementG().DeliberateComp()
	// fmt.Printf("Garde %s délibère...\n", g.Id())
}

func (g *Garde) Act(env *Environment) {
	// Déplacement basé sur les perceptions et délibérations
	g.ComportementG().ActComp(env)
}

func (c ComportementGardeClassique) PerceptComp(env *Environment) {
	c.Parent.SetPercepts(env.GetInfoInSight_Opacity(c.Parent.Position(), c.Parent.DistanceVision(), 0., 360.))

	if (c.Parent.Plan().getMaxHeight() == -1) && (c.Parent.Plan().getMaxWidth() == -1) {
		c.Parent.setPlan(*env.Map) // on ne donne pas le pointeur mais bien un copie du premier instant
	}
}

func (c ComportementGardeClassique) DeliberateComp() {
	// On lui set son premier objectif
	if c.Parent.Objectif() == (PositionFloat{-1, -1}) {
		c.Parent.SetObjectif(GetRandomObjectif(&c.Parent.plan, c.Parent.Position(), 50))
	}

	// On met à jour l'état d'urgence
	if !c.Parent.Urgence() {
		for _, info_agt := range c.Parent.Percepts().VisibleAgents {
			if animal, ok := info_agt.Agent.(*Animal); ok {
				if animal.Libre() {
					c.Parent.setUrgence(true)
				}
			} else if visiteur, ok := info_agt.Agent.(*Visiteur); ok {
				if visiteur.Panique() {
					c.Parent.setUrgence(true)
				}
			}
		}
	}

	seBalade := false

	// début de la liste de condition pour choisir l'action
	if !c.Parent.Urgence() { // Cas ou il n'y a pas d'urgence
		seBalade = true
	} else { // Cas ou on est en urgence
		if c.Parent.AnimalCapture() != nil { // Si on a un animal actuellement capturé
			if Distance(c.Parent.Position(), PositionIntToFloat(c.Parent.AnimalCapture().cageOrigin.Door[0].Position)) < c.Parent.Velocite() { // si la cage est à porter du garde
				c.Parent.SetNextAction(PoseAnimalEnCage)

				// trouver la case derrière la porte
				posPorteCageX, posPorteCageY := c.Parent.AnimalCapture().cageOrigin.Door[0].Position.X, c.Parent.AnimalCapture().cageOrigin.Door[0].Position.Y
				posDerrierePortePossible := []PositionInt{
					{posPorteCageX + 1, posPorteCageY},
					{posPorteCageX - 1, posPorteCageY},
					{posPorteCageX, posPorteCageY + 1},
					{posPorteCageX, posPorteCageY - 1},
				}
				posDerrierePorte := PositionInt{-1, -1}
				for _, pos := range posDerrierePortePossible {
					if (&c.Parent.plan).IsPositionInCage(PositionIntToFloat(pos)) && !(c.Parent.Plan().GetMapPos(pos).Name == "Cage") {
						posDerrierePorte = pos
					}
				}
				posRandomInCage := RandomPositionCage(c.Parent.animalcapture.cageOrigin)
				posPoserAnimal := posDerrierePorte

				posDerrierePorteOccupied, posRandomInCageOccupied := false, false
				if posDerrierePorte == (PositionInt{-1, -1}) {
					fmt.Println("erreur : le garde ne trouve la case derriere la porte de la cage")
					c.Parent.SetNextAction(Attendre)
					return
				} else { // on a bien trouver la case derriere la porte, on souhaite verifier si un animal ou un visiteur se trouve dékà dessus
					for _, agtInfo := range c.Parent.Percepts().VisibleAgents {
						if posDerrierePorte == PositionFloatToInt(agtInfo.Position) {
							posDerrierePorteOccupied = true
						}
						if posRandomInCage == PositionFloatToInt(agtInfo.Position) {
							posRandomInCageOccupied = true
						}
					}
					if !posDerrierePorteOccupied { // Si la case derrière la porte est libre on y pose l'animal
						posPoserAnimal = posDerrierePorte
					} else if !posRandomInCageOccupied { // Sinon on verifie une case random de la cage
						posPoserAnimal = posRandomInCage
					} else { // Sinon on attend le tour l'après qu'une case se libère
						c.Parent.SetNextAction(Attendre)
					}
				}

				c.Parent.SetPosPoserAnimal(PositionIntToFloat(posPoserAnimal))
				if c.Parent.NextAction() == PoseAnimalEnCage {
					c.Parent.SetObjectif(NewRandomObjectif(&c.Parent.plan)) // on définie un nouvel objectif à l'animal
				}
			} else { // Cas où la porte de la cage n'est pas à porté
				caseDevantPorte, err := trouverCaseDevantPorte(c.Parent.AnimalCapture().CageOrigin(), c.Parent.Plan())
				if err != nil {
					c.Parent.SetNextAction(Attendre)
				} else {
					c.Parent.SetChemin(AStar(&c.Parent.plan, c.Parent.Percepts(), c.Parent.Position(), PositionIntToFloat(caseDevantPorte), false))
					c.Parent.SetNextAction(RapprocheAnimalDeSaCage)
				}
			}
		} else { // Si on a pas d'animal capturé
			animalProcheInfo, err := GetNearestAnimal(c.Parent.Percepts())
			if err == nil { // Cas où un animal est repéré
				animalPtr, ok := animalProcheInfo.Agent.(*Animal)
				if !ok {
					fmt.Println("Erreur l'animal dans l'info recu par le garde n'est pas valide")
					// Log un erreur
				}
				if animalPtr.IsSleeping() { // Cas où l'animal est endormie

					if c.Parent.Plan().GetMapPos(PositionFloatToInt(animalPtr.Position())).Name == "Grass" { // si l'animal est déjà dans la cage lorsqu'il s'est fait endormir
						c.Parent.SetCible(animalPtr)
						c.Parent.SetNextAction(EnfermeEtReveilAnimal)
					} else if Distance(c.Parent.Position(), animalProcheInfo.Position) <= c.Parent.Velocite() { // Cas où l'animal est assez proche pour être capturé
						c.Parent.SetCible(animalPtr)
						c.Parent.SetNextAction(CaptureAnimal)
					} else { // Se rapproche de l'animal endormie pour le capturer
						c.Parent.SetObjectif(animalProcheInfo.Position)
						plan := c.Parent.Plan()
						c.Parent.SetChemin(AStar(&plan, c.Parent.Percepts(), c.Parent.Position(), animalProcheInfo.Position, false))
						c.Parent.SetNextAction(GoCheminGarde)
					}
				} else if animalPtr.Libre() { // Cas où l'animal ne dort pas déjà et n'est pas enfermé
					if Distance(c.Parent.Position(), animalProcheInfo.Position) < c.Parent.DistanceTir() { // cas où l'animal est à porté de tir
						c.Parent.SetCible(animalPtr)
						c.Parent.SetNextAction(TirSurAnimal) // tir sur l'animal sans se déplacer
					} else { // L'animal n'est pas à porté de tir
						c.Parent.SetChemin(AStar(&c.Parent.plan, c.Parent.Percepts(), c.Parent.Position(), animalProcheInfo.Position, false))
						c.Parent.SetNextAction(GoCheminGarde)
					}
				} else {
					seBalade = true
				}
			} else { // Cas ou aucun animal n'est repéré
				seBalade = true
			}
		}
	}
	if seBalade {
		plan := c.Parent.Plan()
		if PositionFloatToInt(c.Parent.Position()) == PositionFloatToInt(c.Parent.objectif) || len(c.Parent.Chemin()) == 0 { // cas ou il n'y a pas d'objectif ou il est atteint
			c.Parent.SetObjectif(GetRandomObjectif(&c.Parent.plan, c.Parent.Position(), 30))
		}
		// On se rapproche ensuite de l'objectif
		c.Parent.SetChemin(AStar(&plan, c.Parent.Percepts(), c.Parent.Position(), c.Parent.Objectif(), false))
		c.Parent.SetNextAction(GoCheminGarde)
	}
}

func (c ComportementGardeClassique) ActComp(env *Environment) {
	switch c.Parent.NextAction() {
	case GoCheminGarde:
		MoveTowardsTarget(c.Parent, c.Parent.Velocite(), env)
	case TirSurAnimal:
		// ------ Action ------
		// Déclenche une méthode d'animal qui change son comportement pour le rendre passif
		// Ne bouge pas
		// -----------------------
		c.Parent.Cible().EndorsAnimal()
		c.Parent.SetCible(nil)
		c.Parent.SetNextAction(Erreur)
		env.Stats.nb_endormissement++
	case CaptureAnimal:
		// ------ Action ------
		// Met à jour les états du garde pour qu'il aille le mettre en cage ensuite
		// Ne bouge pas
		// -----------------------
		c.Parent.SetAnimalCapture(c.Parent.Cible())
		c.Parent.SetCible(nil)
		env.Stats.nb_captures++
	case RapprocheAnimalDeSaCage:
		// ------- Action -------
		// Doit se rapprocher de la cage d'origine de l'animal puis appeler une méthode sur l'animal pour qu'il suive le garde
		// Cette méthode doit prendre la case actuelle du garde sur laquelle l'animal va se déplacer
		// -------------------------
		nextPosAnimal := c.Parent.Position()
		MoveTowardsTarget(c.Parent, c.Parent.Velocite(), env)
		c.Parent.AnimalCapture().SuisGarde(nextPosAnimal)
	case PoseAnimalEnCage:
		// ------- Action -------
		// methode sur l'animal pour le mettre en cage (lui remettre son comportement d'origine et set à false "Libre")
		// -------------------------
		env.CloseCage(c.Parent.AnimalCapture().cageOrigin.Door[0].Position)
		c.Parent.AnimalCapture().SeFaitEnferme(c.Parent.PosPoserAnimal())
		c.Parent.AnimalCapture().cageOrigin.Door[0].IsLocked.Islockable = true
		c.Parent.SetAnimalCapture(nil)
	case EnfermeEtReveilAnimal:
		env.CloseCage(c.Parent.Cible().cageOrigin.Door[0].Position)
		c.Parent.Cible().SeFaitEnferme(c.Parent.Cible().Position())
		c.Parent.Cible().cageOrigin.Door[0].IsLocked.Islockable = true
		c.Parent.SetCible(nil)

	case Attendre:
		// On fait rien, zzzzzz
	case Erreur:
		fmt.Println("Erreur dans la selection de le l'action")
	default:
		fmt.Println("Erreur dans la selection de le l'action")
		// Log une erreur dans la simu car pas normal
	}
}

// --------- Fonciton utilitaires utilisé par le garde ---------

func trouverCaseDevantPorte(cage CageData, plan Map) (posCase PositionInt, err error) {
	// trouver la case derrière la porte
	posPorteCageX, posPorteCageY := cage.Door[0].Position.X, cage.Door[0].Position.Y
	posDerrierePortePossible := []PositionInt{
		{posPorteCageX + 1, posPorteCageY},
		{posPorteCageX - 1, posPorteCageY},
		{posPorteCageX, posPorteCageY + 1},
		{posPorteCageX, posPorteCageY - 1},
	}
	posDerrierePorte := PositionInt{-1, -1}
	for _, pos := range posDerrierePortePossible {
		if plan.GetMapPos(pos).Name == "Path" {
			posDerrierePorte = pos
		}
	}
	if posDerrierePorte == (PositionInt{-1, -1}) {
		// fmt.Println("erreur : le garde ne trouve la case derriere la porte de la cage") // Debug string
		return PositionInt{}, fmt.Errorf("erreur : le garde ne trouve la case derriere la porte de la cage")
	} else {
		return posDerrierePorte, nil
	}
}

func RandomPositionCage(cage CageData) PositionInt {
	rand.Seed(time.Now().UnixNano()) // Initialisation du générateur aléatoire

	// Calcul des bornes
	xInit, xMax := cage.Position.X+CageWidth, cage.Position.X+cage.Width-1-CageWidth
	yInit, yMax := cage.Position.Y+CageWidth, cage.Position.Y+cage.Height-1-CageWidth

	// Génération des valeurs
	margeX := xMax - xInit
	margeY := yMax - yInit
	x := xInit
	y := yInit

	if margeX != 0 && margeY != 0 {
		x += rand.Intn(margeX)
		y += rand.Intn(margeY)
	}

	return PositionInt{X: x, Y: y}
}

func (ag *Garde) Start(env *Environment) {
	// log.Printf("%s starting...\n", ag.Id())

	go func() {
		var step int
		for {
			step = <-ag.SyncChan()

			ag.Percept(env)
			ag.Deliberate(env)
			ag.Act(env)

			ag.SyncChan() <- step
		}
	}()
}
