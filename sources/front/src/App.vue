<script setup>
import { RouterLink, RouterView } from 'vue-router'
</script>

<template>
  <div>
    <h1>Panique au Zoo !</h1>
  </div>
  <br>
  <RouterView />
</template>

  <style scoped>

  h1 {
    font-family: 'Arial Black', sans-serif;
    font-size: 4rem;
    text-transform: uppercase;
    text-align: center;
    color: #FF4500; /* Couleur flamboyante pour attirer l'attention */
    text-shadow: 0 0 10px #FFD700, 0 0 20px #FF6347, 0 0 30px #FF4500,
    0 0 40px #FF0000, 0 0 50px #FF4500;
    letter-spacing: 3px;
    background: linear-gradient(45deg, #FF6347, #FFD700, #FF4500);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    animation: flicker 1.5s infinite alternate;
  }

  @keyframes flicker {
    0% { text-shadow: 0 0 5px #FFD700, 0 0 10px #FF6347, 0 0 20px #FF4500; }
    50% { text-shadow: 0 0 15px #FF6347, 0 0 25px #FF4500, 0 0 35px #FF0000; }
    100% { text-shadow: 0 0 5px #FF4500, 0 0 10px #FF6347, 0 0 15px #FFD700; }
  }

header {
  line-height: 1.5;
  max-height: 100vh;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

nav {
  width: 100%;
  font-size: 12px;
  text-align: center;
  margin-top: 2rem;
}

nav a.router-link-exact-active {
  color: var(--color-text);
}

nav a.router-link-exact-active:hover {
  background-color: transparent;
}

nav a {
  display: inline-block;
  padding: 0 1rem;
  border-left: 1px solid var(--color-border);
}

nav a:first-of-type {
  border: 0;
}

@media (min-width: 1024px) {
  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }

  nav {
    text-align: left;
    margin-left: -1rem;
    font-size: 1rem;

    padding: 1rem 0;
    margin-top: 1rem;
  }
}
</style>
