# Liste des agents

## Animaux

- Classe abstraite 
- possède une position 
- possède des attributs de perception
- Booléen (libre ou dehors)
- mémoire ?
- à fuie le zoo : Booléen
- Mort : Booléen 
## Visiteur

- possède une position 
- un objectif ?
- un comportement
- une mémoire (avec méthode de mise a jour)
-  à fuie le zoo : Booléen
- Mort : Booléen

## Garde ?



## Carte

- Taille (l*L)

## Chemin

-Position

## Sortie

-Position

## (Cage / mur) = Clôture (est ce qu'on différencie?)

-Position
-Transparent : Booléen (pour différencier la cage du mur)

## Porte cage

-Position
-Ouvert : Booléen


# UML

```plantuml
abstract Agent <<interface>>{
  Start()
  Percept(Env)
  Deliberate()
  Act(*Env)
}

class Animaux {
 Position : ?
 Comportement : Comportement_Animaux
 Mémoire : ?
 Est_libre : bool
 Mort : bool
}

class Visiteur {
 Position : ?
 Objectif : ?
 Comportement : Comportement_Visiteur
 Mémoire : ?
 A_Fuis : bool
 Mort : bool
}

class Garde {
 Position : ?
 Objectif : ?
 Comportement : Comportement_Garde
 Mémoire : ?
 Mort : bool
 Réparer()
 Fermer()
 Attraper()
}
abstract Comportement {

}

class Comportement_Visiteur { 

}

class Comportement_Garde { 

}

class Comportement_Animaux { 

}

class Carte {
 Taille : (l int, L int)
}

class Objet {
 Position : (int,int)
}

class Chemin{
}

class Sortie{
}

class Cloture{
Transparent : Bool
}

class Porte_Cage{
Ouvert : Bool
PV : int ?
}


Agent <|-- Animaux
Agent <|-- Visiteur
Agent <|-- Garde
Comportement <|-- Comportement_Visiteur
Comportement <|-- Comportement_Animaux
Comportement <|-- Comportement_Garde
Objet <|-- Chemin
Objet <|-- Sortie
Objet <|-- Cloture
Objet <|-- Porte_cage


Animaux "1" - "0..*" Comportement_Animaux
Visiteur "1" - "0..*" Comportement_Visiteur
Garde "1" - "0..*" Comportement_Garde
Carte "1" - "1.." Objet


```


# Type de comportements

## Animaux

- Passif : N'attaque jamais et n'essaye pas de fuir. Se déplace de manière plus ou moins aléatoire sur la carte, peu potentiellement s'enfuire en prenant la sortie
- Agressif : Attaque le plus possible (peut avoir des préférences entre visiteurs / animaux / les deux)
- Affamé : cherche un visiteur à manger puis devient passif
- Intelligent : Cherche à ouvrir les cages des autres animaux
- craintif : tente d'éviter au maximum les autres visiteurs et/ou animaux
- Fugueur : Cherche à s'échapper

## Visiteur

- Craintif : Cherche à atteindre la sortie en évitant les animaux
- Sang-froid : Cherche à atteindre la sortie à tout prix en ignorant les animaux
- Sauveur : Peut reconnaitre les animaux aggressifs et tenter de les attaquer si il sont trop proche d'autres visiteurs
- Suiveur apeuré : Suit les autres visiteurs autour de lui et ne bouge pas si il est seul
- Agent du chaos : Essaye d'ouvrir les portes

## Garde 

- Réparateur : va réparer/fermer les portes
- Protecteur : essaye de défendre au mieux les visiteurs
- Agressif : Court après les animaux qui se sont échappés