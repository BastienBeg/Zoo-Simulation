# IA04 Projet Panique au zoo

## Contributeurs

- Noam Seuret
- Octave Leroy
- Mathieu Kozdeba
- Bastien Beghin

## Sommaire

- Objectifs
- Fonctionnement
- Architecture
- Paramètres intéressants
- Annexes

## Objectifs du projet

Ce projet a pour objectif de répondre à la problématique suivante :

**Comment simuler une rébellion au zoo ?**

Pour répondre à cette question, nous avons implémenté trois types d'agents:

- Agents 'Animal'
- Agents 'Visiteur'
- Agents 'Garde'


## Fonctionnement du projet

Ce projet nécessite l'installation de Node.js et de Go. Les versions utilisées lors de l'élaboration de ce projet sont Node 22.12 et Go 1.23.
Il est également nécessaire d'installer l'outil Vite de Node via la commande suivante :

`npm install vite`

Un script (`start_project.bat` ou `start_project.sh`) est disponible pour lancer le projet, sinon suivre les étapes suivantes:

### Lancement du front

Dans le dossier `ia04-projet/sources/front`, rentrer la commande suivante :

`npm run dev`

Puis accéder au serveur local : 

http://localhost:5173/


### Lancement du back

Dans le dossier `ia04-projet/sources/go`, rentrer la commande suivante :

`go run cmd/main.go`


### Lancement de la simulation 

Rafraîchir la page web.

Il est possible de modifier les paramètres de la simulation. Une fois les paramètres choisis, cliquer sur Lancer la simulation.

![Image Lancement](/docs/Screenshots/lancement_simu.png)


Si la simulation freeze, il suffit normalement de changer de visiteur suivi. 

La simulation s'arrête lorsque le temps choisi est écoulé ou bien s'il n'y a plus de visiteur.

## Architecture et Logique
### Back-End
#### Les agents

Tous les agents possèdent leur propre go routine, communiquent avec la simulation via des canaux de synchronisation et prennent en compte les autres agents et leur environnement. Ils possèdent tous une position et un comportement propre à leur type. Ils ne peuvent pas être deux sur la même case en même temps sauf cas exceptionnel.
Les agents voient à 360° sur une portée limitée mais leur vision est obstruée par les autres agents et des objets. 

##### Les visiteurs
Les visiteurs apparaissent aux différentes entrées du zoo tout au long de la simulation jusqu'à atteindre le nombre max définit lors de l'initialisation de la map. Ce spawn est aussi arrêté si un visiteur meurt ou si 10 s'enfuient. Les fonctions Percept et Act sont identiques pour tous les visiteurs. Dans le zoo, ils se déplacent vers un objectif (une position sur la carte) via l'algorithme A*.
Les visiteurs paniquent quand ils voient un animal libre ou s'ils voient un autre visiteur paniqué (propagation de la panique). 

1. **Basique**: C'est le comportement adopté par la majorité des visiteurs. Celui-ci se promènent dans le zoo en se donnant un objectif aléatoire sur la carte et en y allant en suivant l'algorithme A*. Lorsqu'il voit un animal libre proche, il panique et part dans la direction opposée. Il souhaite alors quitter le zoo et se met à chercher une sortie en se déplaçant de façon aléatoire. Lorsqu'il voit une sortie, il s'y dirige et s'enfuit si aucun animal ne le bloque avant. 
2. **Peureux**: Les visiteurs ont 10% de chances de posséder ce trait. Ils sont identiques aux Basiques à l'exception qu'ils ne bougent plus lorsqu'ils voient un animal libre, paralysés par la peur.
3. **Suiveur**:Les visiteurs ont 20% de chances d'avoir ce caractère. Ceux-ci n'aiment pas être seuls et souhaitent suivre un autre visiteur. Pour cela, il récupère la position du visiteur le plus proche et en fait son objectif. Lorsqu'il panique, il a le même comportement qu'un Basique.
4. **Enfant**: Les visiteurs ont 10% de chances de posséder ce comportement. Celui-ci spawn à la même porte que le visiteur précédent qui est considéré comme son parent. Il récupère alors l'objectif de son parent et s'y dirige avec A*. S'il perd son parent, il se balade de manière aléatoire dans le zoo. Lorsqu'il voit un animal libre proche, il part dans la direction opposée. S'il est paniqué, il continue à suivre son parent mais si son parent disparaît et qu'un garde est proche, il se dirige vers lui, sinon il erre dans le zoo. Il peut sortir du zoo si son parent qu'il suit arrive à sortir ou bien s'il tombe sur une sortie de manière aléatoire.

##### Les animaux

Chacun des comportements a une chance sur 3 d'être sélectionné.

1. **Eléphant**: Les éléphants ont un comportement agressif. Quand ils sont libérés, ils poursuivent les visiteurs pour les écraser.
2. **Singe**: Les singes sont très intelligents, ils savent crocheter des serrures et leur objectif est de libérer tous les animaux du zoo. Ils n'attaquent pas les visiteurs.
3. **Girafe**: Les girafes sont des peureuses. Elles cherchent à éviter les visiteurs et les gardes et les fuient quand ils se rapprochent trop.

Quand ils sont libres, tous récupèrent un objectif (position) aléatoire et y vont grâce à l'algorithme A* sauf si l'environnement les poussent à changer d'objectif (cf ci dessus)

Lorsqu'ils sont enfermés, ils se promènent dans leur cage. 
Lorsqu'ils sont capturés, ils obtiennent le comportement "Endormis" et le garde les ramène dans leur cage respective. Algorithmiquement, c'est l'animal qui se met à suivre le garde quand il l'ordonne, sinon il reste immobile. Quand les animaux sont de retour dans leur cage, ils retrouvent leur comportement d'origine.

##### Les gardes
Le garde n'a qu'un seul comportement. Celui-ci consiste à patrouiller dans le zoo jusqu'à voir un animal libre. Lorsqu'il en perçoit un, il se met à le pourchasser et tire un tranquillisant s'il est à portée. L'animal est alors capturé. S'il y a d'autres animaux libres proches, il s'occupe en priorité de les endormir avant de les ramener dans leur cage. Pour les ramener à leur cage, le garde obtient la position de la porte de la cage et s'y dirige grâce à A*. 


#### Les objets

1. **Sortie** : C'est le lieu d'apparition et de fuite des visiteurs. Dans le zoo, il y a toujours 4 entrées selon les 4 directions cardinales. Une sortie de largeur 4 est équivalente à 4 objets sortie collés.
2. **Mur** : Ils constituent l'enceinte du zoo. Ce sont des cases infranchissables qui bloquent la vision des agents.
3. **Cage** : Les cages ont une longueur et une largeur réglable. Leur enceinte est constituée d'objet **Clôtures** infranchissables qui permettent la vision, et d'une **Porte** qui peut être ouverte via le front et fermée par un garde.


### Front-End

Nous avons utilisé le framework **Vue.js** pour le front de notre projet. Il nous a permis d'avoir un front dès le début du projet et ainsi tester plus facilement la simulation. De plus, des bibliothèques liant Go et Vue.js existaient déjà ce qui a simplifié et réduit le développement de la solution.
  


### Communication Front/Back

La communication entre le back et le front est réalisé par WebSocket et Gorilla. Le back diffuse des évènements serveur qui sont traîtés par le front pour afficher la simulation. Le front envoie également au back les actions de l'utilisateur comme l'ouverture de porte ou le changement de paramètres. 

Lorsqu'il y a trop d'agents, un délai entre le front et le back se crée et augmente au fur et à mesure de la simulation du fait de cette méthode de communication.

## Paramètres intéressants :

Nous considérons une victoire des gardes lorsque la très grande majorité des visiteurs a réussi à s'enfuir. Et réciproquement, une victoire des animaux quand très peu de visiteurs se sont enfuis.
Il est plus intéressant d'ouvrir une cage contenant un singe car celui-ci libèrera les autres animaux. Quand une autre espèce est libérée, la victoire des gardes est quasi assurée. Ainsi dans les configurations présentées ci-dessous, nous avons ouvert une cage de singe.

Une configuration de carte permettant dans la plupart des cas la victoire des gardes est la suivante : 
- Taille de la map : 32x32
- Largeur sortie : 1
- Taille cage : 5x5
- Nombre de cages : 3
- Nombre de visiteurs : 50
- Nombre de gardes : 3

Une victoire des animaux:
- Taille de la map : 64x64
- Largeur sortie : 1
- Taille cage : 5x5
- Nombre de cages : 45
- Nombre de visiteurs : 80
- Nombre de gardes : 3

Résultat très aléatoire:
- Taille de la map : 32x32
- Largeur sortie : 1
- Taille cage : 4x4
- Nombre de cages : 15
- Nombre de visiteurs : 50
- Nombre de gardes : 3


Nous ne pouvons pas assurer une victoire ou défaite d'un camp à 100% avec ces paramètres car une grande partie de la simulation repose sur de l'aléatoire, notamment la distribution des comportements aux agents (animaux et visiteurs) et le déplacement des visiteurs qui peuvent ne pas trouver la sortie, ou des gardes qui ne trouvent pas les animaux.

Il est possible de modifier la fréquence d'apparition d'un comportement. 
Pour les animaux, il suffit de modifier la liste des animaux à faire apparaître à la ligne 42 de environnement.go dans /sources/go/simulation. (Seuls Singe, Elephant et Girafe sont implémentés)
Pour les visiteurs, il faut modifier les valeurs des lignes "if comp < [Valeur à modifier]" de la fonction AddNewVisitors() dans simulation.go, ligne 137.


## Annexes 

Vous trouverez dans la partie docs du projet des screenshots du projet, le support de présentation de soutenance et les UML de conception du projet.  