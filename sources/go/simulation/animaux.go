package simulation

import (
	"errors"
	"fmt"
)

// Comportements des animaux
type TypeAnimal int

const (
	AgressifA TypeAnimal = iota
	Fugueur
	Passif
)

// Espece des animaux, pas forcément egale au comportement
type Espece int

const (
	Elephant Espece = iota
	Singe
	Girafe
	//Lion
)

// Action possible pour les animaux
type ActionAnimal int

const (
	GoChemin ActionAnimal = iota // Go chemin implique de move en suivant l'attribut chemin
	MangeSurLaCase
	OuvrirCage // se déplace sur la case du visiteur le plus proche (la dernière case de l'attribut chemin)
)

type Animal struct {
	Esp                Espece // Espece de l'animal
	ID                 string
	comportementA      Comportement // Comportement est une interface qui implémente les méthode percepts/deliberate/act
	libre              bool         // définie si sa cage a été ouverte
	dansCage           bool         // Si il se trouve dans sa cage d'origine, ouverte ou non
	positionAnimal     PositionFloat
	objectif           PositionFloat
	chemin             []PositionFloat // Liste des prochaines positions qu'il doit suivre
	distanceVue        int             // Distance max de percept
	champDeVision      float64         // Angle de vue sur lequel il peut percevoir
	velocite           float64         // Vitesse de déplacement
	percepts           PerceptionInfo  // struct contenant les informations qu'il a obtenu
	nextAction         ActionAnimal    // Action déterminé par le deliberate
	cageOrigin         CageData
	espece             Espece
	posVisiteurCible   PositionFloat // Position du visiteur qu'il veut manger (agressif)
	idVisiteurCible    string
	cageCible          CageData         // Position de la cage qu'il veut ouvrir (intelligent)
	plan               Map              // Une copie de la carte au début de la simulation
	cageVisite         map[int]CageData // On fait une map car local à l'agent !
	lastCage           CageData
	cornerVisite       []PositionFloat // Liste des coins de la cage qu'il veut ouvrir qu'il a déjà visité
	kill               int             // Nombre de visiteur mangé
	OpenCage           int
	isSleeping         bool          // Si l'animal à été endormi par un garde
	comportementOrigin Comportement  // on sauvegarde son comportement afin de le rétablir au reveil de l'animal
	compteurCapture    int           // Nombre de fois où l'animal a été capturé
	syncChanel         chan int      // Canal utilisé pour contrôler les agents depuis la simulation
	stopChan           chan struct{} // Canal pour arrêter un animal
}

// Constructeur de la struct animal
func NewAnimal(id string, libre bool, pos PositionFloat, vue int, champ float64, vel float64, esp Espece, syncChanel chan int) (ptr *Animal, err error) { // rajouter string comp pour switch case
	temp_animal := &Animal{
		ID:                 id,
		comportementA:      nil,
		libre:              libre,
		dansCage:           true,
		positionAnimal:     pos,
		objectif:           PositionFloat{-1, -1},
		distanceVue:        vue,
		champDeVision:      champ,
		velocite:           vel,
		percepts:           PerceptionInfo{},
		espece:             esp,
		cageOrigin:         CageData{ID: -1}, // initialisation à -1 pour pouvoir verif que la cage n'est pas initialiser avec une vrai valeur
		cageCible:          CageData{ID: -1},
		plan:               Map{MaxWidth: -1, MaxHeight: -1},
		cageVisite:         make(map[int]CageData),
		kill:               0,
		OpenCage:           0,          // nombre de cages ouverte
		isSleeping:         false,      // L'animal est-il endormie par un garde
		comportementOrigin: nil,        // Son comportement d'orgin afin de le rétablir une fois qu'il est reveillé
		compteurCapture:    0,          // Nombre de fois où il a été capturé
		syncChanel:         syncChanel, // Canal de synchronisation afin de controler les actions faites par l'agent
		stopChan:           make(chan struct{}),
	}
	if temp_animal.espece == Singe {
		temp_animal.comportementA = ComportementAnimalIntelligent{temp_animal}
		temp_animal.comportementOrigin = ComportementAnimalIntelligent{temp_animal}
	} else if temp_animal.espece == Elephant {
		temp_animal.comportementA = ComportementAnimalAgressif{temp_animal}
		temp_animal.comportementOrigin = ComportementAnimalAgressif{temp_animal}
	} else if temp_animal.espece == Girafe {
		temp_animal.comportementA = ComportementAnimalFugueur{temp_animal}
		temp_animal.comportementOrigin = ComportementAnimalFugueur{temp_animal}
	}
	return temp_animal, nil
}

// -------------- Accesseurs --------------

func (a *Animal) StopChan() chan struct{} {
	return a.stopChan
}

func (a *Animal) SyncChan() chan int {
	return a.syncChanel
}

func (a *Animal) Type() string {
	return "Animal"

}

func (a *Animal) Id() string {
	return a.ID
}

func (a *Animal) ComportementA() Comportement {
	return a.comportementA
}

func (a *Animal) SetComportementA(comportement Comportement) {
	a.comportementA = comportement
}

func (a *Animal) Espece() Espece {
	return a.espece
}

func (a *Animal) Libre() bool {
	return a.libre
}

func (a *Animal) SetLibre(libre bool) {
	a.libre = libre
}

func (a *Animal) DansCage() bool {
	return a.dansCage
}

func (a *Animal) SetDansCage(dansCage bool) {
	a.dansCage = dansCage
}

func (a *Animal) Position() PositionFloat {
	return a.positionAnimal
}

func (a *Animal) SetPosition(pos PositionFloat) {
	a.positionAnimal = pos
}

func (a *Animal) Objectif() PositionFloat {
	return a.objectif
}

func (a *Animal) SetObjectif(obj PositionFloat) {
	a.objectif = obj
}

func (a *Animal) Chemin() []PositionFloat {
	return a.chemin
}

func (a *Animal) SetChemin(chemin []PositionFloat) {
	a.chemin = chemin
}

func (a *Animal) DistanceVue() int {
	return a.distanceVue
}

func (a *Animal) SetDistanceVue(distance int) {
	a.distanceVue = distance
}

func (a *Animal) ChampDeVision() float64 {
	return a.champDeVision
}

func (a *Animal) SetChampDeVision(champ float64) {
	a.champDeVision = champ
}

func (a *Animal) Velocite() float64 {
	return a.velocite
}

func (a *Animal) SetVelocite(velocite float64) {
	a.velocite = velocite
}

func (a *Animal) Percepts() PerceptionInfo {
	return a.percepts
}

func (a *Animal) SetPercepts(percepts PerceptionInfo) {
	a.percepts = percepts
}

func (a *Animal) NextAction() ActionAnimal {
	return a.nextAction
}

func (a *Animal) SetNextAction(action ActionAnimal) {
	a.nextAction = action
}

func (a *Animal) CageOrigin() CageData {
	return a.cageOrigin
}

func (a *Animal) SetCageOrigin(cage CageData) {
	a.cageOrigin = cage
}

func (a *Animal) PosVisiteurCible() PositionFloat {
	return a.posVisiteurCible
}

func (a *Animal) setPosVisiteurCible(pos PositionFloat) {
	a.posVisiteurCible = pos
}

func (a *Animal) IdVisiteurCible() string {
	return a.idVisiteurCible
}

func (a *Animal) setIdVisiteurCible(id string) {
	a.idVisiteurCible = id
}

func (a *Animal) Plan() *Map {
	return &a.plan
}

func (a *Animal) SetPlan(planDebutSimu Map) {
	a.plan = planDebutSimu
}

func (a *Animal) AddCageVisite(cage CageData) {

	// Ajoute la cage  a celles visité
	a.cageVisite[cage.ID] = cage

	// Dernière cage visité
	a.lastCage = cage
}

func (a *Animal) CageVisite() map[int]CageData {
	return a.cageVisite
}

func (a *Animal) IsSleeping() bool {
	return a.isSleeping
}

func (a *Animal) SetIsSleeping(sleep bool) {
	a.isSleeping = sleep
}

func (a *Animal) CompteurCapture() int {
	return a.compteurCapture
}

func (a *Animal) IncCompteurCapture() {
	a.compteurCapture += 1
}

// -------------- Acces aux fonctions de comportements --------------

func (a *Animal) Percept(env *Environment) {
	// Collecte des informations sur l'environnement
	a.comportementA.PerceptComp(env)
	//fmt.Printf("Animal %s perçoit\n", a.ID)
}

func (a *Animal) Deliberate(env *Environment) {
	// Prise de décision basée sur les perceptions (exemple simple)
	a.comportementA.DeliberateComp()
	//fmt.Printf("Animal %s délibère...\n", a.ID)
}

func (a *Animal) Act(env *Environment) {
	// Déplacement basé sur les perceptions et délibérations
	a.ComportementA().ActComp(env)
}

// -------------- COMPORTEMENT ANIMAL AGRESSIF --------------

// Perception du comportement animal agressif
func (c ComportementAnimalAgressif) PerceptComp(env *Environment) {
	c.Parent.percepts = env.GetInfoInSight_Opacity(c.Parent.Position(), c.Parent.distanceVue, 360., c.Parent.champDeVision)

	temp_cage, isCage := env.Map.GetCageAtpos(c.Parent.positionAnimal)
	// Actualisation des infos de sa cage (si elle est fermé par exemple)
	if isCage && (c.Parent.CageOrigin().ID == -1 || (IsCageDoorInVision(c.Parent.percepts, c.Parent.CageOrigin()))) {
		// print("je set la cage")
		c.Parent.SetCageOrigin(temp_cage)
	}

	if isCage {
		c.Parent.SetDansCage(true)
	}

	if (c.Parent.Plan().getMaxHeight() == -1) && (c.Parent.Plan().getMaxWidth() == -1) {
		c.Parent.SetPlan(*env.Map) // on ne donne pas le pointeur mais bien un copie du premier instant
	}
}

// Deliberate du comportement animal agressif
func (c ComportementAnimalAgressif) DeliberateComp() {
	// Pour l'instant on suppose qu'il n'y a qu'une porte par cage
	c.Parent.checkEtatDeLiberte()

	// Suite de condition afin de determiner son action
	if c.Parent.Libre() {
		visiteurProche, err := GetNearestVisiteur(c.Parent.percepts)
		if err == nil { // Cas où on perçoit un visiteur

			c.Parent.chemin = AStar(&c.Parent.plan, c.Parent.percepts, c.Parent.positionAnimal, visiteurProche.Position, false)
			if visiteurProche.Distance <= c.Parent.velocite { // Cas atteignable
				c.Parent.setIdVisiteurCible(visiteurProche.Agent.Id())
				c.Parent.setPosVisiteurCible(visiteurProche.Position)
				c.Parent.nextAction = MangeSurLaCase
				c.Parent.SetObjectif(GetRandomObjectif(&c.Parent.plan, c.Parent.positionAnimal, 30))
			} else { // cas visiteur non atteignable en 1 tour
				c.Parent.nextAction = GoChemin
			}
		} else { // Cas où il n'y a pas de visiteur perçu
			plan := c.Parent.Plan()
			if PositionFloatToInt(c.Parent.positionAnimal) == PositionFloatToInt(c.Parent.objectif) || len(c.Parent.Chemin()) == 0 { // Cas où l'objectif est atteint ou il y en a pas
				c.Parent.objectif = GetRandomObjectif(&c.Parent.plan, c.Parent.positionAnimal, 30) // On test au max 30 case aléatoire ou on ne bouge pas
				c.Parent.nextAction = GoChemin
				c.Parent.chemin = AStar(plan, c.Parent.Percepts(), c.Parent.positionAnimal, c.Parent.objectif, false)
			} else { // Cas objectif pas encore atteint
				c.Parent.chemin = AStar(plan, c.Parent.Percepts(), c.Parent.positionAnimal, c.Parent.objectif, false)
				c.Parent.nextAction = GoChemin
			}
		}
	} else { // Cas déplacement dans la cage
		caseCage := RandomMoveCage(&c.Parent.plan, c.Parent.Position(), c.Parent.Percepts())
		c.Parent.chemin = []PositionFloat{PositionIntToFloat(caseCage)}
		c.Parent.nextAction = GoChemin
	}
}

// Act du comportement animal agressif
func (c ComportementAnimalAgressif) ActComp(env *Environment) {
	switch c.Parent.nextAction {
	case GoChemin:
		MoveTowardsTarget(c.Parent, c.Parent.Velocite(), env)
	case MangeSurLaCase:
		conflictReq := ConflictEatRequest{
			Agent:      c.Parent,                   // L'ID de l'animal (string)
			VisiteurID: c.Parent.IdVisiteurCible(), // L'ID du visiteur ciblé (string)
			Result:     make(chan bool),            // Canal pour obtenir la réponse
			Action: func(visiteurID string) {
				conflictMoovReq := ConflictMovementRequest{
					Agent:    c.Parent,
					TargetX:  c.Parent.PosVisiteurCible().X,
					TargetY:  c.Parent.PosVisiteurCible().Y,
					CurrentX: c.Parent.Position().X,
					CurrentY: c.Parent.Position().Y,
					Option:   KillMoove,
					Result:   make(chan bool),
				}
				env.ConflMoovementtManager <- conflictMoovReq
				if <-conflictMoovReq.Result {
					env.StopAgent(visiteurID) // Arrêter l'agent visiteur
					env.ListAgents = removeAgentById(env.ListAgents, visiteurID)
					c.Parent.kill++      // Mettre à jour les statistiques de l'animal
					env.Stats.nb_morts++ // Mettre à jour les statistiques globales
				}
			},
		}
		env.ConflicEatingtManager <- conflictReq // Envoi de la requête au ConflictManager
		<-conflictReq.Result
	}
}

// -------------- COMPORTEMENT ANIMAL ENDORMIE --------------
func (c ComportementAnimalEndormie) PerceptComp(env *Environment) {
	// Rien à faire je mimimimi..... zzzzzzzz
}
func (c ComportementAnimalEndormie) DeliberateComp() {
	// Rien à faire je mimimimi..... zzzzzzzz
}
func (c ComportementAnimalEndormie) ActComp(env *Environment) {
	// Rien à faire je mimimimi..... zzzzzzzz
}

// -------------- COMPORTEMENT ANIMAL FUGUEUR --------------
func (c ComportementAnimalFugueur) PerceptComp(env *Environment) {
	c.Parent.percepts = env.GetInfoInSight_Opacity(c.Parent.Position(), c.Parent.distanceVue, 360., c.Parent.champDeVision)

	temp_cage, isCage := env.Map.GetCageAtpos(c.Parent.positionAnimal)
	// Actualisation des infos de sa cage (si elle est fermé par exemple)
	if isCage && (c.Parent.CageOrigin().ID == -1 || (IsCageDoorInVision(c.Parent.percepts, c.Parent.CageOrigin()))) {
		// print("je set la cage")
		c.Parent.SetCageOrigin(temp_cage)
	}

	if isCage {
		c.Parent.SetDansCage(true)
	}

	if (c.Parent.Plan().getMaxHeight() == -1) && (c.Parent.Plan().getMaxWidth() == -1) {
		c.Parent.SetPlan(*env.Map) // on ne donne pas le pointeur mais bien un copie du premier instant
	}
}
func (c ComportementAnimalFugueur) DeliberateComp() {

	c.Parent.checkEtatDeLiberte()

	if !c.Parent.Libre() { // Si il est enfermé
		if c.Parent.CompteurCapture() >= 1 {
			c.Parent.SetObjectif(GetRandomObjectif(&c.Parent.plan, c.Parent.positionAnimal, 50))
			newComp := ComportementAnimalAgressif(c) // Conversion explicite
			c.Parent.comportementA = newComp
			c.Parent.comportementOrigin = newComp

		}
		caseCage := RandomMoveCage(&c.Parent.plan, c.Parent.Position(), c.Parent.Percepts())
		c.Parent.chemin = []PositionFloat{PositionIntToFloat(caseCage)}
		c.Parent.nextAction = GoChemin

	} else { // Si il est libre

		visiteurProche, err := GetNearestVisiteur(c.Parent.percepts)

		if err == nil {
			posVisiteur := visiteurProche.Position

			vect := SubtractPositions(c.Parent.Position(), posVisiteur)
			dist_essais := c.Parent.Velocite()
			var objectif PositionFloat
		Loop:
			for i := dist_essais; i > 0; i-- {
				objectif = SubtractPositions(c.Parent.Position(), MultiplyPositions(vect, -i))
				if c.Parent.plan.IsPositionAccessible(objectif, false) {
					//fmt.Println("on a un beau objectif", objectif)
					c.Parent.SetObjectif(objectif)
					break Loop

				}
			}
			c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
			c.Parent.SetNextAction(GoChemin)
			return
		} else {
			c.Parent.SetChemin(AStar(c.Parent.Plan(), c.Parent.percepts, c.Parent.Position(), c.Parent.Objectif(), false))
			c.Parent.SetNextAction(GoChemin)
		}

	}
}
func (c ComportementAnimalFugueur) ActComp(env *Environment) {
	switch c.Parent.nextAction {
	case GoChemin:
		MoveTowardsTarget(c.Parent, c.Parent.Velocite(), env)
	}
}

// -------------- Comportement animal intelligent --------------

func (c ComportementAnimalIntelligent) PerceptComp(env *Environment) {

	// percepts de ce qu'il peut voir
	c.Parent.percepts = env.GetInfoInSight_Opacity(c.Parent.Position(), c.Parent.distanceVue, 360., c.Parent.champDeVision)

	// Savoir si c'est une cage ou non ou il est !
	temp_cage, isCage := env.Map.GetCageAtpos(c.Parent.positionAnimal)

	// Actualisation des infos de sa cage (si elle est fermé par exemple)
	// Si pas libre
	if isCage && c.Parent.CageOrigin().ID == -1 { // || (IsCageDoorInVision(c.Parent.percepts, c.Parent.CageOrigin()))) && !c.Parent.Libre() {
		// set sa cage d'origine
		c.Parent.SetCageOrigin(temp_cage)
		c.Parent.AddCageVisite(temp_cage)
	} else if isCage && (IsCageDoorInVision(c.Parent.percepts, c.Parent.CageOrigin())) {
		// Met à jour sa cage d'origine
		c.Parent.SetCageOrigin(temp_cage)
	}

	if isCage {

		// s'il est dans la cage alors met à true
		c.Parent.SetDansCage(true)
	}

	// On lui donne le plan du zoo
	if (c.Parent.Plan().getMaxHeight() == -1) && (c.Parent.Plan().getMaxWidth() == -1) {
		c.Parent.SetPlan(*env.Map) // on ne donne pas le pointeur mais bien un copie du premier instant
	}

	// Rien ne change sur les percepts ils perçoit les mêmes choses
}

// Deliberate du comportement animal intelligent
func (c ComportementAnimalIntelligent) DeliberateComp() {

	c.Parent.checkEtatDeLiberte()

	// S'il est libre
	if c.Parent.Libre() {

		// S'il n'as pas de cage cible
		if c.Parent.cageCible.ID < 0 {

			// Récupére la cage la plus proche qu'il n'as jamais vue ou rien
			cage, err := c.Parent.GetNearestCageLockUnseen()

			if err == nil { // S'il y a une cage

				// Cage cible a mettre
				c.Parent.cageCible = cage

				// atteint le coin en prend un autre; ou bien la porte si disponible
				// Si voit direct la porte pas besoin a corriger
				cornerProche, distance := c.Parent.GetDoorOrCornerCage(&c.Parent.cageCible)

				// Renvoie distance négative s'il voit la porte déjà ouverte
				if distance < 0 {
					// Prend un objectif au hasard
					// Dit qu'on a bien vu la cage
					c.Parent.AddCageVisite(c.Parent.cageCible)
					c.Parent.cageCible = CageData{ID: -1}
					c.Parent.cornerVisite = []PositionFloat{}
					c.Parent.SetObjectif(GetIntelligentObjectif(c.Parent, &c.Parent.plan, 50))
					c.Parent.nextAction = GoChemin
					c.Parent.chemin = AStar(&c.Parent.plan, c.Parent.Percepts(), c.Parent.positionAnimal, c.Parent.objectif, false)
					return
				}

				c.Parent.SetObjectif(cornerProche)
				c.Parent.setPosVisiteurCible(cornerProche)

				if cornerProche.Y > 0 && cornerProche.X > 0 && c.Parent.plan.Grille[int(cornerProche.Y)][int(cornerProche.X)] != CageDoor { // sinon va vers le corner pas la porte
					// fmt.Println("Va au corner !")
					c.Parent.chemin = AStar(&c.Parent.plan, c.Parent.percepts, c.Parent.positionAnimal, cornerProche, false)
					c.Parent.nextAction = GoChemin
				} else {
					// fmt.Println("Va a porte")
					// Porte en vue
					// Si c'est la porte qu'il voit fermé et qu'il peut l'atteindre
					if distance-1 <= c.Parent.velocite { // Cas atteignable
						// fmt.Println("Peut ouvrir ! ")

						// Va ouvrir la cage
						c.Parent.nextAction = OuvrirCage

						// A redefinir pour le prochain objectif que ce soit loin de l'animal intelligent
						c.Parent.SetObjectif(GetIntelligentObjectif(c.Parent, &c.Parent.plan, 30))
						// fmt.Println("Nouvel Objectif", c.Parent.Objectif())

					} else {

						// cas porte de cage non atteignable en 1 tour
						// Ou qu'il ne la voit pas encore
						// va au coin ou se rapproche de la porte
						c.Parent.chemin = AStar(&c.Parent.plan, c.Parent.percepts, c.Parent.positionAnimal, cornerProche, false)
						c.Parent.nextAction = GoChemin
					}

				}

			} else {

				// fmt.Println("PAs de cage percu par", c.Parent.ID)

				// Cas où il n'y a pas de cage perçu
				plan := c.Parent.Plan()

				if PositionFloatToInt(c.Parent.positionAnimal) == PositionFloatToInt(c.Parent.objectif) || len(c.Parent.Chemin()) == 0 { // Cas où l'objectif est atteint ou il y en a pas
					c.Parent.SetObjectif(GetIntelligentObjectif(c.Parent, &c.Parent.plan, 50))
					c.Parent.nextAction = GoChemin
					c.Parent.chemin = AStar(plan, c.Parent.Percepts(), c.Parent.positionAnimal, c.Parent.objectif, false)
				} else { // Cas objectif pas encore atteint, va vers l'objectif
					c.Parent.chemin = AStar(plan, c.Parent.Percepts(), c.Parent.positionAnimal, c.Parent.objectif, false)
					c.Parent.nextAction = GoChemin
				}
			}
		} else { // Deja une cible en vue

			// fmt.Println("deja une cible en vue par", c.Parent.ID)
			// atteint le coin en prend un autre
			cornerProche, distance := c.Parent.GetDoorOrCornerCage(&c.Parent.cageCible)

			porteCage, err := trouverCaseDevantPorte(c.Parent.cageCible, c.Parent.plan)

			c.Parent.SetObjectif(cornerProche)
			c.Parent.setPosVisiteurCible(cornerProche)

			// Récupérer l'extrémité la plus proche de la case pas déjà vue ou la porte si on la voie !
			if distance < 0 { // Voit que la porte est ouverte
				c.Parent.AddCageVisite(c.Parent.cageCible)
				c.Parent.cageCible = CageData{ID: -1}
				c.Parent.cornerVisite = []PositionFloat{}
				c.Parent.SetObjectif(GetIntelligentObjectif(c.Parent, &c.Parent.plan, 50))
				c.Parent.nextAction = GoChemin
				c.Parent.chemin = AStar(&c.Parent.plan, c.Parent.Percepts(), c.Parent.positionAnimal, c.Parent.objectif, false)
			} else if err != nil || ((cornerProche.X != float64(porteCage.X)) && (cornerProche.Y != float64(porteCage.Y))) {
				//  c.Parent.plan.Grille[int(cornerProche.Y)][int(cornerProche.X)] != CageDoor { // sinon va vers le corner ou porte
				// fmt.Println("ICI en vrai")
				//fmt.Println(c.Parent.plan.Grille[int(cornerProche.X)][int(cornerProche.Y)])
				c.Parent.chemin = AStar(&c.Parent.plan, c.Parent.percepts, c.Parent.positionAnimal, cornerProche, false)
				c.Parent.nextAction = GoChemin
			} else {

				// Pas c'est la porte en vue
				// Si c'est la porte qu'il voit fermé et qu'il peut l'atteindre
				if distance <= 2 { // Cas atteignable

					// Va ouvrir la cage
					c.Parent.nextAction = OuvrirCage

					// A redefinir pour le prochain objectif que ce soit loin de l'animal intelligent
					c.Parent.SetObjectif(GetIntelligentObjectif(c.Parent, &c.Parent.plan, 30))

				} else {
					// cas porte de cage non atteignable en 1 tour
					// Ou qu'il ne la voit pas encore
					// va au coin ou se rapproche de la porte
					c.Parent.chemin = AStar(&c.Parent.plan, c.Parent.percepts, c.Parent.positionAnimal, cornerProche, false)
					c.Parent.nextAction = GoChemin
				}

			}

		}
	} else { // Cas déplacement dans la cage
		caseCage := RandomMoveCage(&c.Parent.plan, c.Parent.Position(), c.Parent.Percepts())
		c.Parent.chemin = []PositionFloat{PositionIntToFloat(caseCage)}
		c.Parent.nextAction = GoChemin
	}
}

// Act du comportement animal intelligent
func (c ComportementAnimalIntelligent) ActComp(env *Environment) {

	switch c.Parent.nextAction {
	case GoChemin:

		MoveTowardsTarget(c.Parent, c.Parent.Velocite(), env)

	case OuvrirCage:

		// Ouvre la cage a la position requise
		env.OpenCage(int(c.Parent.cageCible.Door[0].Position.Y), int(c.Parent.cageCible.Door[0].Position.X))

		// Enlève la position dans le conflict manager
		conflictReq := ConflictMovementRequest{
			Agent:    c.Parent,
			TargetX:  float64(c.Parent.cageCible.Door[0].Position.X),
			TargetY:  float64(c.Parent.cageCible.Door[0].Position.Y),
			CurrentX: c.Parent.Position().X,
			CurrentY: c.Parent.Position().Y,
			Option:   OpenCage,
			Result:   make(chan bool),
		}
		env.ConflMoovementtManager <- conflictReq

		// Stats
		env.Stats.nb_ouvertures_int++

		// Ajoute la cage a la cible
		c.Parent.AddCageVisite(c.Parent.cageCible)

		// Enleve le visiteur cible
		c.Parent.setPosVisiteurCible(PositionFloat{X: -1, Y: -1})

		c.Parent.cageCible = CageData{ID: -1}
		c.Parent.cornerVisite = []PositionFloat{}

	default:
		// Log une erreur dans la simu car pas normal
	}
}

// -------------- Fonction des animaux --------------
func (a *Animal) EndorsAnimal() {
	compPassif := ComportementAnimalEndormie{a}
	a.SetComportementA(compPassif)
	a.SetIsSleeping(true)
}

func (a *Animal) ReveilAnimal() {
	a.comportementA = a.comportementOrigin
	a.SetIsSleeping(false)
}

func (a *Animal) SuisGarde(posGarde PositionFloat) {
	if !a.IsSleeping() {
		// log erreur
	} else {
		a.SetPosition(posGarde)
	}
}

func (a *Animal) SeFaitEnferme(posAnimal PositionFloat) {
	a.SetPosition(posAnimal)
	a.IncCompteurCapture()
	a.SetLibre(false)
	a.ReveilAnimal()
}

// Renvoie la dernière cage visité
// S'il n'y a pas de dernière cage visité renvoie une erreur
func (a *Animal) LastCage() (cage CageData, err error) {

	if len(a.cageVisite) == 0 {
		return CageData{}, errors.New("pas de cage visite")
	}

	return a.CageVisite()[len(a.CageVisite())-1], nil
}

// Retourne la cage qu'il a vus pour la stocker dans les cages vus si pas déjà le cas
// renvoie l'info par copie pour pas qu'il puisse avoir l'information de façon illimité
func (a *Animal) GetNearestCageLockUnseen() (cage CageData, err error) {

	var isCage bool

	// Position des portes ouvertes
	var posDoorOpen []PositionInt

	// Slice des cage possible dans celles vus !
	// map des cages possibles
	var cagePossible map[int]CageData = make(map[int]CageData)

	for _, objinfo := range a.percepts.VisibleObjects { // Sur tous les objets vus

		// Voit une porte de cage pas ouverte, va direct dessus
		if objinfo.Element.Name == "CageDoor" {
			// Renvoie direct la cage a cette position
			return a.Plan().CageDoorAtPos(objinfo.Position)
		}

		// Voit des portes ouvertes les stockes dans
		if objinfo.Element.Name == "CageDoorOpen" {
			posDoorOpen = append(posDoorOpen, objinfo.Position)
		}

		// S'il voit de l'herbe donc se rend compte que c'est une cage ou bien s'il voit une porte ferrmé
		if objinfo.Element.Name == "Grass" {

			//Regarde si déjà dans une des cages déjà vu
			for _, cage := range cagePossible {
				if objinfo.Position.X >= cage.Position.X &&
					objinfo.Position.X <= (cage.Position.X+cage.Width) &&
					objinfo.Position.Y >= cage.Position.Y &&
					objinfo.Position.X <= (cage.Position.X+cage.Height) {
					continue
				}
			}

			// sinon pas encore vus
			// Récupére la cage a cette position
			cage, isCage = a.plan.GetCageAtpos(PositionIntToFloat(objinfo.Position))

			if isCage { // S'il voit une cage et que déjà dans son historique
				if _, exists := a.cageVisite[cage.ID]; exists {
					continue
				} else { // Sinon si pas dans historique ni dans celle deja vu !
					cagePossible[cage.ID] = cage
				}
			}
		}
	}

	// Récupère la cage et l'erreur s'il y en a une
	cage, err = a.CheckDoorOfCage(cagePossible, posDoorOpen)
	return
}

func (a *Animal) CheckDoorOfCage(cagePossible map[int]CageData, posDoorOpen []PositionInt) (cage CageData, err error) {
	// Verification que la porte n'est pas déjà ouverte
	for _, cage := range cagePossible {
		// Vérifie si la porte pas dans les
		for ind, doorcage := range posDoorOpen {
			// Si dans les portes ouvertes, alors n'y vas pas et ajoute dans les cages déjà vu
			if cage.Door[0].Position == doorcage {

				// enleve la porte des vus car une porte n'appartient qu'à une cage
				posDoorOpen = append(posDoorOpen[:ind], posDoorOpen[ind+1:]...)

				// Dit dans déjà vu par l'animal
				a.cageVisite[cage.ID] = cage

				// passe a la prochaine cage
				continue
			} else {
				// Cage pas vu ni ouverte on y va !
				return cage, nil
			}
		}
	}
	// Si rien pas de cage jamais vu !
	return CageData{ID: -1}, errors.New("pas de cage à cette position")

}

// Fonction renvoyant toutes les open door vus avec leur position
func (a *Animal) PerceptOpenDoor() (posdoor []PositionInt) {

	for _, objInfos := range a.Percepts().VisibleObjects {
		if objInfos.Element.Name == "CageDoorOpen" {
			posdoor = append(posdoor, objInfos.Position)
		}
	}
	return
}

func (a *Animal) GetDoorOrCornerCage(cage *CageData) (objectif PositionFloat, distmin float64) {

	// Ajout des corners de la cage
	if len(a.cornerVisite) == 0 {
		a.cornerVisite = append(a.cornerVisite, AddPositions(PositionIntToFloat(cage.Position), PositionFloat{X: -1, Y: -1}))
		a.cornerVisite = append(a.cornerVisite, AddPositions(PositionIntToFloat(cage.Position), PositionFloat{X: -1, Y: float64(cage.Height) + 1}))
		a.cornerVisite = append(a.cornerVisite, AddPositions(PositionIntToFloat(cage.Position), PositionFloat{X: float64(cage.Width), Y: -1}))
		a.cornerVisite = append(a.cornerVisite, AddPositions(PositionIntToFloat(cage.Position), PositionFloat{X: float64(cage.Width), Y: float64(cage.Height)}))
	}

	// regarde si la porte est dans les percepts
	poscagedoor := cage.Door[0].Position

	for _, obj := range a.percepts.VisibleObjects {
		if obj.Position.X == poscagedoor.X && obj.Position.Y == poscagedoor.Y {
			if obj.Element.Name == "CageDoorOpen" {
				return PositionFloat{X: -1, Y: -1}, -1
			}
			// Sinon la porte n'est pas ouverte
			posCaseDevantDoor, err := trouverCaseDevantPorte(*cage, a.plan)
			if err != nil {
				fmt.Println("Erreur de case devant la porte")
			} else {
				return PositionIntToFloat(posCaseDevantDoor), Distance(PositionIntToFloat(obj.Position), a.Position())
			}

		}
	}

	// Si a atteint son objectif ou bien, pas d'objectif
	if PositionFloatToInt(a.positionAnimal) == PositionFloatToInt(a.objectif) ||
		(a.PosVisiteurCible().X == -1 && a.PosVisiteurCible().Y == -1) {

		// Distance minimale initiale
		distmin := Distance(a.Position(), a.cornerVisite[0])
		target := a.cornerVisite[0]
		indTarget := 0

		// Parcourir les coins pour trouver le plus proche
		for ind, corner := range a.cornerVisite {
			distactu := Distance(a.Position(), corner)
			if a.plan.IsPositionAccessible(target, false) &&
				((distactu > 1 && distactu < distmin) || distmin < 1) {
				distmin = distactu
				target = corner
				indTarget = ind
			}
		}

		// Retirer le coin sélectionné de la liste
		a.cornerVisite = append(a.cornerVisite[:indTarget], a.cornerVisite[indTarget+1:]...)
		return target, distmin
	}

	return a.objectif, Distance(a.posVisiteurCible, a.Position())

}

// Permet de verifier qu'un animal est libre ou pas tout en mettant à jour les attributs qui doivent l'être
func (a *Animal) checkEtatDeLiberte() {

	// Pour l'instant on suppose qu'il n'y a qu'une porte par cage
	tempLibre := a.Libre()

	//fmt.Println()
	var tempCageFerme bool

	// S'il a une cage
	if a.CageOrigin().ID >= 0 {

		// regarde s'il elle est fermé ou non
		tempCageFerme = a.CageOrigin().Door[0].IsLocked.Islockable

	} else {
		tempCageFerme = false // Dans le cas ou l'animal est déjà libre (surtout pour le debug)
	}
	// si la cage n'est pas fermé et qu'il n'est pas libre il faut le mettre libre
	if !tempLibre && !tempCageFerme {

		// Met à jour si l'animal est libre avant de suivre la délibération
		a.SetLibre(true)

		// Si pas d'objectif
		if a.Objectif() == (PositionFloat{-1, -1}) {

			// Prend un objectif loin de la dernière porte de cage observés
			// S'il n'en a pas vu prend loin de sa position actuelle
			if a.Esp == Singe {
				a.SetObjectif(GetIntelligentObjectif(a, &a.plan, 50))
			} else {
				a.SetObjectif(GetRandomObjectif(&a.plan, a.positionAnimal, 50))
			}

		}

	} else if tempLibre && tempCageFerme && a.dansCage { // Pas libre
		a.SetLibre(false)
	}
}

func (ag *Animal) Start(env *Environment) {
	// log.Printf("%s starting...\n", ag.Id())

	go func() {
		var step int
		for {
			// On attend qu'un message arrive sur le canal pour agir
			step = <-ag.SyncChan()

			ag.Percept(env)
			ag.Deliberate(env)
			ag.Act(env)

			// Previent qu'on a finit
			ag.SyncChan() <- step
		}
	}()
}
