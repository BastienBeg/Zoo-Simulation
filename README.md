<p align="center">
  <img src="docs/banner.svg" alt="Panique au zoo" width="100%">
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white">
  <img alt="Vue.js" src="https://img.shields.io/badge/Vue.js-3-4FC08D?logo=vuedotjs&logoColor=white">
  <img alt="Docker" src="https://img.shields.io/badge/Docker-compose-2496ED?logo=docker&logoColor=white">
  <img alt="Licence MIT" src="https://img.shields.io/badge/licence-MIT-green">
</p>

# Panique au zoo

**Comment simuler une rébellion au zoo ?**

Projet réalisé fin 2024 dans le cadre de l'UV IA04 (systèmes multiagents) à l'Université de Technologie de Compiègne, en équipe de quatre. Des animaux s'échappent de leurs cages, des visiteurs paniquent et des gardes tentent de reprendre le contrôle. Chaque agent tourne dans sa propre goroutine et la simulation est affichée en direct dans le navigateur.

![Simulation en cours](docs/Screenshots/capture_3.png)

## Sommaire

- [Démarrage rapide](#démarrage-rapide)
- [Architecture et logique](#architecture-et-logique)
- [Paramètres intéressants](#paramètres-intéressants)
- [Annexes](#annexes)
- [Équipe](#équipe)
- [Licence](#licence)

## Démarrage rapide

### Avec Docker (recommandé)

Seul Docker est nécessaire.

```bash
docker compose up --build
```

Ouvrir ensuite http://localhost:5173. Seul ce port est exposé, le front redirige lui-même le WebSocket vers le back. Si le port est déjà pris, on peut en choisir un autre.

```bash
FRONT_PORT=3000 docker compose up --build
```

### Sans Docker

Il faut Go 1.23 et Node.js 22 (ce sont les versions utilisées pendant le projet). Le script installe les dépendances du front au premier lancement puis démarre le back et le front.

```bash
./start_project.sh        # Linux et macOS
start_project.bat         # Windows
```

Ou à la main, dans deux terminaux.

```bash
cd sources/go && go run ./cmd           # back, port 8080
cd sources/front && npm install && npm run dev   # front, http://localhost:5173
```

En développement, Vite redirige `/ws` vers le back sur `localhost:8080`. Pour viser un autre back, on peut définir `VITE_WS_URL` (par exemple `ws://mon-hote:8080/ws`).

Sous WSL, il faut installer Node.js côté Linux (par exemple avec [nvm](https://github.com/nvm-sh/nvm)). Le npm de Windows, visible dans le PATH, ne fonctionne pas dans le système de fichiers Linux. Docker évite ce problème.

### Lancer une simulation

Dans l'interface, choisir les paramètres puis cliquer sur **Lancer la simulation**. La simulation s'arrête quand le temps choisi est écoulé ou quand il n'y a plus de visiteur. Si l'affichage semble figé, changer de visiteur suivi suffit en général à le relancer.

![Paramètres de la simulation](docs/Screenshots/lancement_simu.png)

Le serveur accepte les connexions WebSocket de toutes les origines. C'est pratique pour une démo en local, mais il ne faut pas l'exposer tel quel sur Internet.

## Architecture et logique
### Back-End
#### Les agents

Tous les agents possèdent leur propre go routine, communiquent avec la simulation via des canaux de synchronisation et prennent en compte les autres agents et leur environnement. Ils possèdent tous une position et un comportement propre à leur type. Ils ne peuvent pas être deux sur la même case en même temps sauf cas exceptionnel.
Les agents voient à 360° sur une portée limitée mais leur vision est obstruée par les autres agents et des objets. 

##### Les visiteurs
Les visiteurs apparaissent aux différentes entrées du zoo tout au long de la simulation jusqu'à atteindre le nombre max défini lors de l'initialisation de la map. Ce spawn s'arrête aussi quand plus de 10 visiteurs se sont enfuis. Les fonctions Percept et Act sont identiques pour tous les visiteurs. Dans le zoo, ils se déplacent vers un objectif (une position sur la carte) via l'algorithme A*.
Les visiteurs paniquent quand ils voient un animal libre ou s'ils voient un autre visiteur paniqué (propagation de la panique). 

1. **Basique**: C'est le comportement adopté par la majorité des visiteurs. Celui-ci se promènent dans le zoo en se donnant un objectif aléatoire sur la carte et en y allant en suivant l'algorithme A*. Lorsqu'il voit un animal libre proche, il panique et part dans la direction opposée. Il souhaite alors quitter le zoo et se met à chercher une sortie en se déplaçant de façon aléatoire. Lorsqu'il voit une sortie, il s'y dirige et s'enfuit si aucun animal ne le bloque avant. 
2. **Peureux**: Les visiteurs ont 10% de chances de posséder ce trait. Ils sont identiques aux Basiques à l'exception qu'ils ne bougent plus lorsqu'ils voient un animal libre, paralysés par la peur.
3. **Suiveur** : Les visiteurs ont 20% de chances d'avoir ce caractère. Ceux-ci n'aiment pas être seuls et souhaitent suivre un autre visiteur. Pour cela, il récupère la position du visiteur le plus proche et en fait son objectif. Lorsqu'il panique, il a le même comportement qu'un Basique.
4. **Enfant**: Les visiteurs ont 20% de chances de posséder ce comportement. Celui-ci spawn à la même porte que le visiteur précédent qui est considéré comme son parent. Il récupère alors l'objectif de son parent et s'y dirige avec A*. S'il perd son parent, il se balade de manière aléatoire dans le zoo. Lorsqu'il voit un animal libre proche, il part dans la direction opposée. S'il est paniqué, il continue à suivre son parent mais si son parent disparaît et qu'un garde est proche, il se dirige vers lui, sinon il erre dans le zoo. Il peut sortir du zoo si son parent qu'il suit arrive à sortir ou bien s'il tombe sur une sortie de manière aléatoire.

##### Les animaux

Chacun des comportements a une chance sur 3 d'être sélectionné.

1. **Eléphant**: Les éléphants ont un comportement agressif. Quand ils sont libérés, ils poursuivent les visiteurs pour les écraser.
2. **Singe**: Les singes sont très intelligents, ils savent crocheter des serrures et leur objectif est de libérer tous les animaux du zoo. Ils n'attaquent pas les visiteurs.
3. **Girafe**: Les girafes sont des peureuses. Elles cherchent à éviter les visiteurs et les gardes et les fuient quand ils se rapprochent trop.

Quand ils sont libres, tous récupèrent un objectif (position) aléatoire et y vont grâce à l'algorithme A* sauf si l'environnement les pousse à changer d'objectif (cf ci dessus)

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

La communication entre le back et le front est réalisée par WebSocket et Gorilla. Le back diffuse des évènements serveur qui sont traités par le front pour afficher la simulation. Le front envoie également au back les actions de l'utilisateur comme l'ouverture de porte ou le changement de paramètres. 

Lorsqu'il y a trop d'agents, un délai entre le front et le back se crée et augmente au fur et à mesure de la simulation du fait de cette méthode de communication.

## Paramètres intéressants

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

Le dossier `docs` contient des captures d'écran, le [support de soutenance](docs/IA04%20-%20Soutenance.pdf) et les UML de conception. Le dossier `Reunion` garde les listes de tâches hebdomadaires de l'équipe.

## Équipe

- Noam Seuret
- Octave Leroy
- Mathieu Kozdeba
- Bastien Beghin

Ce dépôt est une copie du projet original, publiée avec l'accord de toute l'équipe.

## Licence

Distribué sous licence MIT, voir le fichier [LICENSE](LICENSE).
