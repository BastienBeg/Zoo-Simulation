<script setup>
import { onMounted, ref } from 'vue'
import way5 from '@/assets/images/way5.png'
import wall from '@/assets/images/wall.png'
import insideCage from '@/assets/images/inside_cage.png'
import cageDoorClosed from '@/assets/images/cageDoorClosed.png'
import cageDoorOpen from '@/assets/images/cageDoorOpened.png'
import cage from '@/assets/images/cage.png'
import visitorImg from '@/assets/images/visitor.png'
import child from '@/assets/images/child.png'
import Elephant from '@/assets/images/elephant.png'
import Monkey from '@/assets/images/monkey.png'
import cageTopLeft from '@/assets/images/cageTopLeft.png'
import cageTopRight from '@/assets/images/cageTopRight.png'
import cageBottomLeft from '@/assets/images/cageBottomLeft.png'
import cageBottomRight from '@/assets/images/cageBottomRight.png'
import cageVertical from '@/assets/images/cageVertical.png'
import cageHorizontal from '@/assets/images/cageHorizontal.png'
import garde from '@/assets/images/garde.png'
import captured from '@/assets/images/captured.png'
import Girafe from '@/assets/images/giraffe.png'

// Adresse du back. Par défaut on passe par le même hôte et le même port que la page (proxy /ws),
// ce qui évite tout conflit de port. Modifiable via VITE_WS_URL.
const WS_URL =
  import.meta.env.VITE_WS_URL ||
  `${window.location.protocol === 'https:' ? 'wss' : 'ws'}://${window.location.host}/ws`
const connected = ref(false)

const ws = ref(null)
const animals = ref([])
const visitors = ref([])
const gardes = ref([])
const map = ref([]) // Grille réactive
const typeMapping = ref({}) // Mapping des types
const endSimu = ref(false)

const connectWebSocket = () => {
  ws.value = new WebSocket(WS_URL)

  ws.value.onopen = () => {
    connected.value = true
    console.log('WebSocket connected')
  }

  ws.value.onmessage = (event) => {
    const data = JSON.parse(event.data)
    if ((data.grid && data.typeMapping)) {
      console.log('Carte reçue :', data)
      map.value = data.grid // Met à jour la grille
      typeMapping.value = data.typeMapping // Met à jour le mapping des types
    } else if (data.type === "map_update") {
      console.log('Maj map :', data)
      map.value = data.map.grid
      typeMapping.value = data.map.typeMapping
    } else if (data.animals) {
      // console.log(data)
      animals.value = data.animals
      visitors.value = data.visitors
      gardes.value = data.gardes
      focusedAnimalId.value = animals.value[focusedAnimalIndex.value]
      focusedVisitorId.value = visitors.value[focusedVisitorIndex.value]
      focusedGardeId.value = gardes.value[focusedGardeIndex.value]
      // console.log(data)
    } else if (data.type === 'open_cage') {
      const { x, y } = data
      map.value[x][y] = 6 // Met à jour la cellule dans la grille
    } else if (data.type === 'cage_closed') {
      const { x, y } = data
      map.value[y][x] = 4 // Met à jour la cellule dans la grille
    } else if (data.type === "end_simu") {

      // Mise à joue des statistiques
      Stats.value.numberVisiteur = data.nb_visiteur
      Stats.value.numberCapture = data.nb_captures
      Stats.value.numberEndor = data.nb_endormissement
      Stats.value.numberCapture = data.nb_captures
      Stats.value.numberFuite = data.nb_fuites
      Stats.value.numberKill = data.nb_morts
      Stats.value.numberOpen = data.nb_ouvertures_int

      endSimu.value = true

    } else {
      console.log('Data : ', data)
    }
    // console.log(map.value)
  }

  ws.value.onclose = () => {
    connected.value = false
    console.log('WebSocket disconnected, nouvelle tentative dans 2 s')
    setTimeout(connectWebSocket, 2000)
  }
}

const typeToImage = {
  // Path: way,
  Wall: wall,
  Grass: insideCage,
  Cage: cage, // Fallback image for undefined cage types
  CageTopLeft: cageTopLeft,
  CageTopRight: cageTopRight,
  CageBottomLeft: cageBottomLeft,
  CageBottomRight: cageBottomRight,
  CageVertical: cageVertical,
  CageHorizontal: cageHorizontal,
  CageDoor: cageDoorClosed,
  CageDoorOpen: cageDoorOpen,
}
const pathImages = ref({}) // Initialisation comme une propriété réactive



function determineCageType(x, y) {
  const isCage = (cell) =>
    typeMapping.value[cell] === 'Cage' ||
    typeMapping.value[cell] === 'CageDoor' ||
    typeMapping.value[cell] === 'CageDoorOpen'

  const top = y > 0 ? isCage(map.value[y - 1][x]) : false
  const bottom = y < map.value.length - 1 ? isCage(map.value[y + 1][x]) : false
  const left = x > 0 ? isCage(map.value[y][x - 1]) : false
  const right = x < map.value[0].length - 1 ? isCage(map.value[y][x + 1]) : false

  if (top && left) return 'CageBottomRight'
  if (top && right) return 'CageBottomLeft'
  if (bottom && left) return 'CageTopRight'
  if (bottom && right) return 'CageTopLeft'
  if (top || bottom) return 'CageVertical'
  if (left || right) return 'CageHorizontal'

  return 'Cage' // Default fallback
}

const typeToString = {
  Path: 'way',
  Wall: 'wall',
  Exit: 'Exit',
  Grass: 'insideCage',
  Cage: 'cage',
  CageDoor: 'CageDoor',
  CageDoorOpen: 'cageDoorOpen',
}

// Méthode pour vérifier la position d'un animal
function getAnimalAtPosition(x, y) {
  return animals.value.find((a) => a.x === x && a.y === y)
}

function getAnimalImage(x, y) {
  let animal = animals.value.find((a) => a.x === x && a.y === y)
  return getAnimalImageFromEspece(animal)
}

function getVisitorImage(x,y){
  let visitor=visitors.value.find((a) => a.x === x && a.y === y)
  return getVisitorImageFromComportement(visitor)
}

function getAnimalImageFromEspece(animal) {
  if (animal.isSleeping === true) {
    return captured
  }
  switch (animal.espece) {
    case 0:
      return Elephant
    case 1:
      return Monkey
    case 2:
      return Girafe
  }
}


function getVisitorImageFromComportement(visitor){
  if (visitor.enfant === true){
    return child
  } else {
    return visitorImg
  }
}
// Méthode pour vérifier la position d'un visiteur
function getVisitorAtPosition(x, y) {
  return visitors.value.find((v) => v.x === x && v.y === y)
}
function getGardeAtPosition(x, y) {
  return gardes.value.find((v) => v.x === x && v.y === y)
}

const openCage = (cell, x, y) => {
  console.log(cell, x, y)
  if (typeToString[cell] === 'CageDoor') {
    console.log(cell, 'openCage')
    if (ws.value && ws.value.readyState === WebSocket.OPEN) {
      ws.value.send(
        JSON.stringify({
          type: 'open_cage',
          x,
          y,
        }),
      )
    }
  }
}


const getCellClass = (colIndex, rowIndex) => {
  const isFocusedAnimal =
    focusedAnimalId.value?.x === colIndex && focusedAnimalId.value?.y === rowIndex;
  const isGoalLocationAnimal =
    focusedAnimalId.value?.objectif?.X === colIndex && focusedAnimalId.value?.objectif?.Y === rowIndex;
  const isFocusedVisitor =
    focusedVisitorId.value?.x === colIndex && focusedVisitorId.value?.y === rowIndex;
  const isGoalLocationVisitor =
    focusedVisitorId.value?.objectif?.X === colIndex && focusedVisitorId.value?.objectif?.Y === rowIndex;
  const isFocusedGarde =
    focusedGardeId.value?.x === colIndex && focusedGardeId.value?.y === rowIndex;
  const isGoalLocationGarde =
    focusedGardeId.value?.objectif?.X === colIndex && focusedGardeId.value?.objectif?.Y === rowIndex;

  return {
    'focused-animal': isFocusedAnimal,
    'goal-location-animal': isGoalLocationAnimal,
    'focused-visitor': isFocusedVisitor,
    'goal-location-visitor': isGoalLocationVisitor,
    'focused-garde': isFocusedGarde,
    'goal-location-garde': isGoalLocationGarde,
  };
};

const getCellStyle = (cell, colIndex, rowIndex) => {
  // Vérifie si la cellule est focalisée
  const isFocused =
    (focusedAnimalId.value?.x === colIndex && focusedAnimalId.value?.y === rowIndex) ||
    (focusedAnimalId.value?.objectif?.X === colIndex &&
      focusedAnimalId.value?.objectif?.Y === rowIndex) ||
    (focusedVisitorId.value?.x === colIndex && focusedVisitorId.value?.y === rowIndex) ||
    (focusedVisitorId.value?.objectif?.X === colIndex &&
      focusedVisitorId.value?.objectif?.Y === rowIndex)

  // Si la cellule est focalisée
  if (isFocused) {
    return {
      backgroundImage: '',
      backgroundColor: '',
    }
  }

  if (typeMapping.value[cell] === 'Exit') {
    // const exitType = determineExitType(colIndex, rowIndex)
    return {
      backgroundColor: '#eaa56c',
      backgroundImage: ``,
    }
  }

  // Si la cellule est une cage
  if (typeMapping.value[cell] === 'Cage') {
    return {
      backgroundImage: `url(${typeToImage[determineCageType(colIndex, rowIndex)]})`,
      backgroundColor: '#eaa56c',
    }
  }

  if (typeMapping.value[cell] === 'CageDoorOpen') {
    return {
      backgroundImage: `url(${typeToImage[typeMapping.value[cell]]})`,
      backgroundColor: '#eaa56c',
    }
  }

  if (typeMapping.value[cell] === 'Path') {
    const image = way5
    return {
      backgroundImage: `url(${image})`,
      backgroundColor: '',
    }
  }

  // Style par défaut pour les autres types
  return {
    backgroundImage: `url(${typeToImage[typeMapping.value[cell]]})`,
    backgroundColor: '',
  }
}

// Les paramètres par défaut de la map
const mapSettings = ref({
    numberOfCages :20,
    height: 60,
    width: 60,
    exitWidth: 1,
    cageHeight: 5,
    cageWidth: 5,
    maxVisitor: 50,
   numberOfGarde: 3,
    timeSimu : 600,
});

// Les paramètres par défaut de la map
const Stats = ref({
    numberVisiteur :0,
    numberFuite: 0,
    numberKill: 0,
    numberOpen: 0,
    numberCapture: 0,
    numberEndor: 0,
});


const mapSettingsTemp = ref({
    numberOfCages :20,
    height: 60,
    width: 60,
    exitWidth: 1,
    cageHeight: 5,
    cageWidth: 5,
    maxVisitor: 50,
    numberOfGarde: 3,
    timeSimu : 600,
});




const onMapSettingsChange = () => {
  // Mettre à jour les valeurs locales, mais ne pas envoyer immédiatement
  if (mapSettingsTemp.value.numberOfCages && mapSettingsTemp.value.numberOfCages !== '' && mapSettingsTemp.value.numberOfCages >=1 ) {
    mapSettings.value.numberOfCages = parseInt(mapSettingsTemp.value.numberOfCages);
  }

  if (mapSettingsTemp.value.height && mapSettingsTemp.value.height !== '' && mapSettingsTemp.value.height >=20 && mapSettingsTemp.value.numberOfCages<=128) {

    mapSettings.value.height = parseInt(mapSettingsTemp.value.height);
  }

  if (mapSettingsTemp.value.width && mapSettingsTemp.value.width !== '' && mapSettingsTemp.value.width >=20 && mapSettingsTemp.value.width<=128) {

    mapSettings.value.width = parseInt(mapSettingsTemp.value.width);
  }

  if (mapSettingsTemp.value.exitWidth && mapSettingsTemp.value.exitWidth !== '' && mapSettingsTemp.value.exitWidth >=1 && mapSettingsTemp.value.exitWidth<=20) {
    mapSettings.value.exitWidth = parseInt(mapSettingsTemp.value.exitWidth);
  }

  if (mapSettingsTemp.value.cageHeight && mapSettingsTemp.value.cageHeight !== '' && mapSettingsTemp.value.cageHeight >=4 && mapSettingsTemp.value.cageHeight<=15) {
    mapSettings.value.cageHeight = parseInt(mapSettingsTemp.value.cageHeight);
  }

  if (mapSettingsTemp.value.cageWidth && mapSettingsTemp.value.cageWidth !== '' && mapSettingsTemp.value.cageWidth >=4 && mapSettingsTemp.value.cageWidth<=15) {
    mapSettings.value.cageWidth = parseInt(mapSettingsTemp.value.cageWidth);
  }

  if (mapSettingsTemp.value.maxVisitor && mapSettingsTemp.value.maxVisitor !== '' && mapSettingsTemp.value.maxVisitor >=1 && mapSettingsTemp.value.maxVisitor<=100) {
    mapSettings.value.maxVisitor = parseInt(mapSettingsTemp.value.maxVisitor);
  }

  if (mapSettingsTemp.value.numberOfGarde && mapSettingsTemp.value.numberOfGarde !== '' && mapSettingsTemp.value.numberOfGarde >=1 && mapSettingsTemp.value.numberOfGarde<=15) {
    mapSettings.value.numberOfGarde = parseInt(mapSettingsTemp.value.numberOfGarde);
  }

  if (mapSettingsTemp.value.timeSimu && mapSettingsTemp.value.timeSimu !== '' && mapSettingsTemp.value.timeSimu >=1) {
    mapSettings.value.timeSimu = parseInt(mapSettingsTemp.value.timeSimu);
  }

  // Envoyer les données au serveur uniquement si elles ont été modifiées
  if (ws.value && ws.value.readyState === WebSocket.OPEN) {
    ws.value.send(
      JSON.stringify({
        type: 'change_map',
        settings: mapSettings.value,
      }),
    );
  }
};

const start_simulation = () => {
  // Envoyer les paramètres au serveur lors du démarrage de la simulation
  if (ws.value && ws.value.readyState === WebSocket.OPEN) {
    simulationStarted.value = true;
    ws.value.send(
      JSON.stringify({
        type: 'start_simulation',
      }),
    );
  }
};

const closeEndScreen = () => {
  endSimu.value = false;
  simulationStarted.value = false
  ws.value.send(
      JSON.stringify({
        type: 'change_map',
        settings: mapSettings.value,
      }),
    );
};

const currentVitesse = ref(5); // Valeur initiale
const currentVitesseBack = ref(5); // Valeur initiale

const onVitesseChange = () => {
  vitesseChange(currentVitesse.value);
};

const onVitesseBackChange = () => {
  vitesseBackChange(currentVitesseBack.value);
};

const vitesseChange = (vitesse) => {
  vitesse = parseInt(vitesse)
  if (ws.value && ws.value.readyState === WebSocket.OPEN) {
    ws.value.send(
      JSON.stringify({
        type: 'vitesse_change',
        vitesse,
      }),
    );
  }
};

const vitesseBackChange = (vitesse) => {
  vitesse = parseInt(vitesse)
  if (ws.value && ws.value.readyState === WebSocket.OPEN) {
    ws.value.send(
      JSON.stringify({
        type: 'vitesse_back_change',
        vitesse,
      }),
    );
  }
};

const focusedAnimalIndex = ref(0)
const focusedVisitorIndex = ref(0)
const focusedAnimalId = ref(-1)
const focusedVisitorId = ref(-1)
const focusedGardeIndex = ref(0)
const focusedGardeId = ref(-1)
const simulationStarted = ref(false)
// Fonction pour changer le focus sur l'animal
const changeFocusedAnimal = (direction) => {
  if (direction === 'next') {
    focusedAnimalIndex.value = (focusedAnimalIndex.value + 1) % animals.value.length
  } else if (direction === 'prev') {
    focusedAnimalIndex.value =
      (focusedAnimalIndex.value - 1 + animals.value.length) % animals.value.length
  }
  focusedAnimalId.value = animals.value[focusedAnimalIndex.value]
}

const changeFocusedVisitor = (direction) => {
  if (direction === 'next') {
    focusedVisitorIndex.value = (focusedVisitorIndex.value + 1) % visitors.value.length
  } else if (direction === 'prev') {
    focusedVisitorIndex.value =
      (focusedVisitorIndex.value - 1 + visitors.value.length) % visitors.value.length
  }
  focusedVisitorId.value = visitors.value[focusedVisitorIndex.value]
}

const changeFocusedGarde = (direction) => {
  if (direction === 'next') {
    focusedGardeIndex.value = (focusedGardeIndex.value + 1) % gardes.value.length
  } else if (direction === 'prev') {
    focusedGardeIndex.value =
      (focusedGardeIndex.value - 1 + visitors.value.length) % gardes.value.length
  }
  focusedGardeId.value = visitors.value[focusedGardeIndex.value]
}

onMounted(() => {
  connectWebSocket()
})
</script>

<template>
  <main class="main">
    <div id="map">
      <div>
        <!-- Section paramètres de la map -->
        <div v-if="!simulationStarted" class="end-screen">
          <div class="end-screen-content">
          <h3>Paramètres de la map</h3>
          <div>
          <label for="number-of-cages">Nombres max de cages :</label>
          <input id="number-of-cages" type="number" v-model="mapSettingsTemp.numberOfCages" min="1"  step="1" @input="onMapSettingsChange" />
          <div><small>(Min : 1)</small></div>

          </div>

          <div>
          <label for="map-width">Largeur de la map :</label>
          <input id="map-width" type="number" v-model="mapSettingsTemp.width" min="20" max="128" @input="onMapSettingsChange" />
          <div><small>(Min : 20, Max : 128 )</small></div>
          </div>

          <div>
          <label for="map-height">Hauteur de la map :</label>
          <input id="map-height" type="number" v-model="mapSettingsTemp.height" min="20" max="128" @input="onMapSettingsChange"/>
          <div><small>(Min : 20, Max : 128 )</small></div>
          </div>

          <div>
          <label for="exit-width">Largeur des sorties :</label>
          <input id="exit-width" type="number" v-model="mapSettingsTemp.exitWidth" min="1" max="20" @input="onMapSettingsChange"/>
          <div>
          <small>(Min : 1, Max : 20 )</small>
          </div>
          </div>

          <div>
          <label for="cage-height">Hauteur max des cages :</label>
          <input id="cage-height" type="number" v-model="mapSettingsTemp.cageHeight" min="4" max="15" @input="onMapSettingsChange" />
          <div>
          <small>(Min : 4, Max : 15 )</small>
          </div>
          </div>

          <div>
          <label for="cage-width">Largeur max des cages :</label>
          <input id="cage-width" type="number" v-model="mapSettingsTemp.cageWidth" min="4" max ="15" @input="onMapSettingsChange" />
          <div>
          <small>(Min : 4, Max : 15 )</small>
          </div>
          </div>

          <div>
          <label for="cage-width">Nombre max de visiteurs :</label>
          <input id="cage-width" type="number" v-model="mapSettingsTemp.maxVisitor" min="1" max="100"  @input="onMapSettingsChange" />
          <div>
          <small>(Min : 1, Max : 100)</small>
          </div>
          </div>

            <div>
              <label for="cage-width">Nombre de gardes :</label>
              <input id="cage-width" type="number" v-model="mapSettingsTemp.numberOfGarde" min="1" max="15"  @input="onMapSettingsChange" />
              <div>
                <small>(Min : 1, Max : 15)</small>
              </div>
            </div>

          <div>
          <label for="cage-width">Temps de simulation :</label>
          <input id="cage-width" type="number" v-model="mapSettingsTemp.timeSimu" min="1"  @input="onMapSettingsChange" />
          <div>
          <small>(Min : 1)</small>
          </div>
          </div>


                  <!-- Bouton de lancement de simulation -->
        <p v-if="!connected" class="connection-error">
            Connexion au serveur impossible ({{ WS_URL }}). Vérifiez que le back est lancé, nouvelle tentative en cours.
          </p>
          <button class="nav-button" :disabled="!connected" @click="start_simulation">Lancer la simulation</button>
      </div>

        </div>


        <!-- Contrôles de simulation -->
        <div>
        <label for="vitesse-slider" style="font-size: 20px">Vitesse de mise à jour : {{ currentVitesse }} step/s - </label>
        <input
          id="vitesse-slider"
          class="styled-slider vitesse-slider"
          type="range"
          min="1"
          :max="currentVitesseBack"
          step="1"
          v-model="currentVitesse"
          @input="onVitesseChange"
        />
      </div>
        <div>
          <label for="vitesse-back-slider" style="font-size: 20px">Vitesse de la simulation : {{ currentVitesseBack }} fps - </label>
          <input
            id="vitesse-back-slider"
            class="styled-slider vitesse-back-slider"
            type="range"
            min="1"
            max="20"
            step="1"
            v-model="currentVitesseBack"
            @input="onVitesseBackChange"
          />
        </div>

        <div v-for="(row, rowIndex) in map" :key="rowIndex" class="row">
          <div
            v-for="(cell, colIndex) in row"
            :key="colIndex"
            class="cell"
            :class="getCellClass(colIndex, rowIndex)"
            :style="getCellStyle(cell, colIndex, rowIndex)"
            @click="openCage(typeMapping[cell], rowIndex, colIndex)"
          >
            <!-- Affiche un animal si présent -->
            <img
              v-if="getAnimalAtPosition(colIndex, rowIndex)"
              :src="getAnimalImage(colIndex, rowIndex)"
              class="cell"
              alt="Animal"
            />
            <!-- Affiche un visiteur si présent -->
            <img
              v-if="getVisitorAtPosition(colIndex, rowIndex)"
              :src="getVisitorImage(colIndex, rowIndex)"
              class="cell"
              alt="Visitor"
            />
            <img
              v-if="getGardeAtPosition(colIndex, rowIndex)"
              :src="garde"
              class="cell"
              alt="Visitor"
            />
          </div>
        </div>
      </div>
    </div>
    <div id="infos">
      <div class="focus-section">
        <h2>Animal Suivi</h2>
        <div v-if="animals.length" class="focus-card">
          <button class="nav-button" @click="changeFocusedAnimal('prev')">Précédent</button>
          <div class="focus-content">
            <img style="width: 40px" :src="getAnimalImageFromEspece(animals[focusedAnimalIndex])">
            <p>ID : {{ animals[focusedAnimalIndex].id }}</p>
            <p>Position : X - {{ parseInt(animals[focusedAnimalIndex].x) }} / Y - {{ parseInt(animals[focusedAnimalIndex].y) }}</p>
            <p v-if="animals[focusedAnimalIndex].objectif.X !=-1">Objectif : X -  {{parseInt(animals[focusedAnimalIndex].objectif.X) }} / Y - {{parseInt(animals[focusedAnimalIndex].objectif.Y) }} </p>
            <p v-else >Objectif : dans sa cage </p>
            <p>Nombre de visiteur tué : {{animals[focusedAnimalIndex].meurtre }}</p>
            <p v-if="animals[focusedAnimalIndex].isSleeping">Capturé par un garde</p>
          </div>
          <button class="nav-button" @click="changeFocusedAnimal('next')">Suivant</button>
        </div>
        <p v-else>Aucun animal à suivre.</p>
      </div>
      <div class="focus-section">
        <h2>Visiteur Suivi</h2>
        <div v-if="visitors.length" class="focus-card">
          <button class="nav-button" @click="changeFocusedVisitor('prev')">Précédent</button>
          <div class="focus-content">
            <img style="width: 40px" :src="getVisitorImageFromComportement(visitors[focusedVisitorIndex])">

            <p>ID : {{ visitors[focusedVisitorIndex].id }}</p>
            <p>
             Position :  X - {{ parseInt(visitors[focusedVisitorIndex].x) }} / Y - {{ parseInt(visitors[focusedVisitorIndex].y) }}
            </p>
            <p>Objectif : X -  {{parseInt(visitors[focusedVisitorIndex].objectif.X) }} / Y - {{ parseInt(visitors[focusedVisitorIndex].objectif.Y) }} </p>
            <p v-if="visitors[focusedVisitorIndex].panique">Paniqué</p>
          </div>
          <button class="nav-button" @click="changeFocusedVisitor('next')">Suivant</button>
        </div>
        <p v-else>Aucun visiteur à suivre.</p>
      </div>
      <div class="focus-section">
        <h2>Garde Suivi</h2>
        <div v-if="gardes.length" class="focus-card">
          <button class="nav-button" @click="changeFocusedGarde('prev')">Précédent</button>
          <div class="focus-content">
            <img style="width: 40px" :src="garde">
            <p>ID : {{ gardes[focusedGardeIndex].id }}</p>
            <p>
              Position :  X - {{ parseInt(gardes[focusedGardeIndex].x) }} / Y - {{ parseInt(gardes[focusedGardeIndex].y) }}
            </p>
            <p>Objectif : X -  {{ parseInt(gardes[focusedGardeIndex].objectif.X) }} / Y - {{parseInt(gardes[focusedGardeIndex].objectif.Y) }} </p>
            <p v-if="gardes[focusedGardeIndex].panique">Paniqué</p>
          </div>
          <button class="nav-button" @click="changeFocusedGarde('next')">Suivant</button>
        </div>
        <p v-else>Aucun Garde à suivre.</p>
      </div>
    </div>
    <!-- Écran de fin focus-section-->
    <div
      v-if="endSimu"
      class="end-screen"
    >
      <div class="end-screen-content">
        <h2>Simulation terminée !</h2>
        <h3>Voici les statistiques finales :</h3>
          <p>Nombre de visiteurs : {{parseInt(Stats.numberVisiteur)}}</p>
          <p>Nombre de captures : {{ Stats.numberCapture }}</p>
          <p>Nombre d'endormissements : {{ Stats.numberEndor }}</p>
          <p>Nombre de fuites : {{ Stats.numberFuite }}</p>
          <p>Nombre de morts : {{ Stats.numberKill }}</p>
          <p>Nombre d'ouvertures par des animaux intelligent : {{ Stats.numberOpen }}</p>
        <button @click="closeEndScreen">Fermer</button>
      </div>
    </div>
  </main>
</template>

<style scoped>
.connection-error {
  color: #b00020;
  font-size: 12px;
  margin: 8px 0;
}

.nav-button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.row {
  display: flex;
}

.focused-animal {
  background-color: green !important;
  border: 2px solid darkgreen;
}

.goal-location-animal {
  background-color: darkgreen !important; /* Objectif de l'animal "focused" */
  border: 2px solid green;
}

.cell {
  width: 20px;
  height: 20px;
  text-align: center;
  line-height: 20px;
}

.cell {
  width: 20px;
  height: 20px;
  background-size: cover;
  background-repeat: no-repeat;
}

image .cell {
  width: 100%;
}

.focused-visitor {
  background-color: blue;
  border: 2px solid darkblue;
}

.goal-location-visitor {
  background-color: darkblue;
  border: 2px solid blue;
}


.focused-garde {
  background-color: yellow !important;
  border: 2px solid darkgoldenrod;
}

.goal-location-garde {
  background-color: darkgoldenrod !important;
  border: 2px solid yellow;
}


.cell img {
  transition: transform 1s ease-in-out;
}

.nav-button {
  padding: 10px 15px;
  border: none;
  border-radius: 5px;
  background-color: #416c41;
  color: white;
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.nav-button:hover {
  background-color: #0056b3;
}

.focus-section {
  color: #444;
  background: #dec6ba;
  border: 5px #483036 solid;
  padding: 20px;
  border-radius: 12px;
  box-shadow: 0 6px 15px rgba(0, 0, 0, 0.1);
  max-width: 600px;
  min-width: 250px;
  margin: 20px auto;
}

.focus-card {
  display: grid;
  grid-template-columns: 1fr;
  gap: 15px;
}

.focus-item {
  display: flex;
  align-items: flex-start;
  gap: 15px;
  padding: 15px;
  border-radius: 10px;
  background: #f8f9fa;
  border: 1px solid #ddd;
  transition:
    box-shadow 0.3s ease,
    transform 0.3s ease;
}

.focus-item:hover {
  transform: translateY(-5px);
  box-shadow: 0 6px 12px rgba(0, 0, 0, 0.1);
}

.focus-item .icon {
  width: 50px;
  height: 50px;
  border-radius: 50%;
  background: #007bff;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: bold;
}

.focus-content {
  flex-grow: 1;
  display: flex;
  flex-direction: column;
}

.focus-content .title {
  font-size: 16px;
  font-weight: bold;
  margin-bottom: 8px;
  color: #333;
}

.focus-content .details {
  font-size: 14px;
  line-height: 1.6;
  color: #666;
}

.focused-visitor {
  border: 2px solid #64b5f6;
  background: #e3f2fd;
}

.focused-animal {
  border: 2px solid #81c784;
  background: #e8f5e9;
}

.main {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 1500px;
  gap: 20px;
}

/* Général pour tous les sliders */
.styled-slider {
  -webkit-appearance: none; /* Supprime l'apparence native */
  width: 50%;
  height: 10px;
  background: linear-gradient(to right, #4caf50, #2196f3);
  border-radius: 5px;
  outline: none;
  opacity: 0.9;
  transition: opacity 0.2s ease-in-out;
  margin: 10px 0;
}

.styled-slider:hover {
  opacity: 1;
}

/* Style du curseur */
.styled-slider::-webkit-slider-thumb {
  -webkit-appearance: none;
  appearance: none;
  width: 20px;
  height: 20px;
  background: #ff5722;
  border-radius: 50%;
  cursor: pointer;
  transition: transform 0.2s ease-in-out;
}

.styled-slider::-webkit-slider-thumb:hover {
  transform: scale(1.2);
}

.styled-slider::-moz-range-thumb {
  width: 20px;
  height: 20px;
  background: #ff5722;
  border-radius: 50%;
  cursor: pointer;
  transition: transform 0.2s ease-in-out;
}

.styled-slider::-moz-range-thumb:hover {
  transform: scale(1.2);
}

/* Ajout de ticks pour une meilleure lisibilité */
.vitesse-slider {
  background: linear-gradient(to right, #5567de, #f44336);
}

.vitesse-back-slider {
  background: linear-gradient(to right, #5567de, #f44336);
}

.end-screen {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background: #dec6ba;
  color: #444;
  border: 5px #483036 solid;
  padding: 20px;
  border-radius: 12px;
  box-shadow: 0 6px 15px rgba(0, 0, 0, 0.1);
  width: 400px;
  z-index: 1000;
}

.end-screen-content {
  background: white;
  color: black;
  padding: 20px;
  border-radius: 10px;
  text-align: center;
}

.end-screen button {
  margin-top: 20px;
  padding: 10px 20px;
  background-color: #416c41;
  color: white;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.end-screen button:hover {
  background-color: #0056b3;
}

</style>
