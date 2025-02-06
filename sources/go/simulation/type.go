package simulation

// Constantes dans toutes la simulation
const (
	Path         = 0
	Wall         = 1
	Cage         = 2
	Exit         = 3
	CageDoor     = 4
	Grass        = 5
	CageDoorOpen = 6

	// Taille de la map
	MapWidth         = 60
	MapHeight        = 60
	ExitWidth        = 2
	WallWidth        = 2
	PathWidth        = 3
	CageWidth        = 1
	TopCageWidth     = 4
	TopCageHeigth    = 4
	CenterCageSquare = 2
	MidCageWidth     = 2
	MidCageHeigth    = 2
	BottomCageWidth  = 1
	BottomCageHeigth = 1
	DoorCageWidth    = 1
	CageOfWidth      = 5
	CageHeigth       = 5
	// Intelligence de déplacement
	IntDep = 10

	// A_star profondeur
	DepthAStar    = 10
	MaxVisitor    = 50
	NumberOfGarde = 3
	DistanceBetweenCage20
	NumberOfCage = 20
)

type StatsEnv struct {
	nb_morts          int
	nb_fuites         int
	nb_endormissement int
	nb_captures       int
	nb_ouvertures_int int
}

type Map struct {
	MaxWidth  int
	MaxHeight int
	Grille    [][]int
	Cages     []*CageData
	Exits     []*ExitData
}

// -------- Types temporaire en attendnt leur implémentation --------
type Agent interface {
	//Start()

	Id() string

	Percept(env *Environment)
	Deliberate(env *Environment)
	Act(env *Environment)

	// Getter et setter des structures
	Position() PositionFloat
	SetPosition(float PositionFloat)
	//
	//// Objectif
	Objectif() PositionFloat
	SetObjectif(float PositionFloat)
	//
	//// Chemin
	Chemin() []PositionFloat
	SetChemin([]PositionFloat)

	//// Si atteint la position de son chemin
	//NextChemin()
	//
	//// Velocite
	Velocite() float64
	SetVelocite(float64)
	//
	SyncChan() chan int
	StopChan() chan struct{}

	//
	Type() string

	Start(*Environment)
}

type Comportement interface {
	PerceptComp(env *Environment)
	DeliberateComp()
	ActComp(env *Environment)
}

// Element static
type StaticElement struct {
	// obj            ObjectType
	Name           string
	IsPassable     bool // On peut passer dessus
	VisibleThrough bool
	IsDestructible bool
}

type CageData struct {
	ID       int
	Position PositionInt // position de la cage, de son centre
	Door     []DoorData  // liste des portes de ces cages
	Width    int
	Height   int
}

type DoorData struct {
	ID       int
	Position PositionInt // Position de la porte dans la map
	Height   int
	Width    int
	IsLocked Lockable // pour avoir les clés des door
}

type ExitData struct {
	ID       int
	Position PositionInt
	Width    int      // largeur de la sortie
	Height   int      // hauteur de la sortie
	IsLocked Lockable // savoir si fermé et les clés
}

type Lockable struct {
	Islockable bool
	Keys       []string // Liste des clés pouvant ouvrir
}

// On fait une map entre les constantes et les structures, plus sécurisés
var elementProperties = map[int]StaticElement{
	Path:         {Name: "Path", IsPassable: true, VisibleThrough: true, IsDestructible: true},
	Wall:         {Name: "Wall", IsPassable: false, VisibleThrough: false, IsDestructible: false},
	Cage:         {Name: "Cage", IsPassable: false, VisibleThrough: true, IsDestructible: true},
	Exit:         {Name: "Exit", IsPassable: true, VisibleThrough: false, IsDestructible: true},
	CageDoor:     {Name: "CageDoor", IsPassable: false, VisibleThrough: false, IsDestructible: true},
	CageDoorOpen: {Name: "CageDoorOpen", IsPassable: true, VisibleThrough: true, IsDestructible: true},
	Grass:        {Name: "Grass", IsPassable: true, VisibleThrough: true, IsDestructible: true},
}

// -------- Fin types temporaire --------

// Direction représente les 8 directions possibles
type Direction int

// Structure pour stocker les informations perçues
type PerceptionInfo struct {
	VisibleAgents  []AgentInfo
	VisibleObjects []ObjectInfo
}

type AgentInfo struct {
	Agent     Agent
	TypeAgent string // "Animal" ou "Visiteur" ou "Garde"
	Position  PositionFloat
	Distance  float64
	Width     float64
}

type ObjectInfo struct {
	Element         *StaticElement
	Position        PositionInt
	Distance        float64
	Width           float64
	VisibleThrought bool
}

// Type utilisé uniquement pour la fonction d'angle mort
type CombinedInfo struct {
	Type     string // "Agent" ou "Object"
	Distance float64
	Width    float64
	Position PositionFloat
	Agent    *AgentInfo
	Object   *ObjectInfo
}

// Noeud pour la recherche de chemin
type PathNode struct {
	Position PositionFloat // Position du noeud
	GCost    float64       // Coût pour atteindre ce nœud, coût actuelle
	HCost    float64       // Coût estimé jusqu'à la destination
	FCost    float64       // Coût total (GCost + HCost)
	Parent   *PathNode     // Noeud dont on peut arriver
	Index    int           // Utilisé pour connaitre le noeud
}

// PriorityQueue est la file de priorité, connaître le meilleur chemin
type PriorityQueue []*PathNode

type PositionFloat struct {
	X float64
	Y float64
}

type PositionInt struct {
	X int
	Y int
}

type ComportementAnimalAgressif struct {
	Parent *Animal
}

type ComportementAnimalEndormie struct {
	Parent *Animal
}

type ComportementGardeClassique struct {
	Parent *Garde
}

type ComportementAnimalIntelligent struct {
	Parent *Animal
}

type ComportementAnimalFugueur struct {
	Parent *Animal
}
