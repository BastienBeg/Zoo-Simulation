
# Uml test 


```plantuml

class Simulation {
	Env : Environment
	Run()
	Log()
	Print()
}

class Environment {
	ListeAgent : []Agent
	Map : [][]int
	GetInfoInSight_Opacity()
	AddAgent()
}

abstract Agent {
	Position : int, int
	Env : *Environment
	Mémoire : []PerceptionInfo
	A_Fuis : bool
	Mort : bool

	Strart()
	Percept(*Env)
	Deliberate()
	Act(*Env)
}

class PerceptionInfo {
	ListeAgentInfo : []*AgentInfo
	ListeStaticElemInfo : []*StaticElemInfo
}

class AgentInfo {
	Agent : Agent
	Position : Position
	Distance : float64
	Width : float64
}

class StaticElemInfo {
	ElemType : int
	Position :Position
	Distance : float64
	Width : float64
	VisibleThrought : bool
}

class Animaux {
 Est_libre : bool
 Espece : string
}

class Visiteur {
 Objectif : ?
}

abstract Comportement {
	Parent : *Agent
	Percept(*Env)
	Deliberate()
	Act(*Env)
}

Agent <|-- Animaux
Agent <|-- Visiteur
Agent *--"1..1" Comportement

Simulation *-- Environment
Environment o-- Agent
PerceptionInfo *-- StaticElemInfo
PerceptionInfo *-- AgentInfo
Agent *-- PerceptionInfo



```


- Memoire - >uniquement représentation de la map
- Remettre les comportement spécifiques, visiteurs animaux
- Map c'est une struct
- Vitesse