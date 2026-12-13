<script setup lang="ts">
import { paused, reducedMotion } from '../site';

function light(event: PointerEvent) {
  if (paused.value || reducedMotion.value || event.pointerType === 'touch') return;
  const target = event.currentTarget as HTMLElement;
  const box = target.getBoundingClientRect();
  const radius = box.height * 1.12;
  const letters = Array.from(target.querySelectorAll('i'));
  const strengths = letters.map((letter) => {
    const bounds = letter.getBoundingClientRect();
    const d = (bounds.left + bounds.width / 2 - event.clientX) / radius;
    return Math.max(0, 1 - d * d) ** 2;
  });
  letters.forEach((letter, i) => letter.style.setProperty('--lit', String(strengths[i])));
}
function reset(event: PointerEvent) {
  (event.currentTarget as HTMLElement)
    .querySelectorAll('i')
    .forEach((el) => el.style.removeProperty('--lit'));
}
</script>

<template>
  <h1 lang="en" aria-label="Read Smarter With AI">
    <span
      v-for="(word, row) in ['Read ', 'Smarter ', 'With ']"
      :key="row"
      class="line"
      @pointermove="light"
      @pointerleave="reset"
      aria-hidden="true"
    >
      <span v-for="(char, i) in word" :key="i" class="letter" :style="{ '--i': i + row * 4 }"
        ><i>{{ char }}</i></span
      ><b v-if="row === 2">
        <span class="metal">AI</span>
        <svg viewBox="0 0 180 100" fill="none" aria-hidden="true">
          <defs>
            <linearGradient id="trail" x1="0" y1=".5" x2="1" y2=".5">
              <stop stop-color="#1981ff" />
              <stop offset=".39" stop-color="#d0f3ff" />
              <stop offset=".79" stop-color="#3b91ff" />
              <stop offset="1" stop-color="#086aff" />
            </linearGradient>
          </defs>
          <path
            d="M29 48C-12 79 3 100 81 70S187 -1 157 9Q148 11 137 16"
            stroke="url(#trail)"
            stroke-width="1.55"
            stroke-linecap="round"
          />
          <path
            class="spark"
            fill="white"
            d="M153 2 C154 16 156 18 169 19 C156 20 154 22 153 36 C152 22 150 20 137 19 C150 18 152 16 153 2Z"
          />
        </svg>
      </b>
    </span>
  </h1>
</template>
<style scoped>
h1 {
  font-size: clamp(62px, min(11.45vw, 18.75svh), 184px);
  font-weight: 800;
  line-height: 0.91;
  letter-spacing: -0.067em;
  word-spacing: 0.035em;
  margin: 0 0 clamp(28px, 4.2svh, 60px) -0.055em;
}
.line {
  display: block;
  white-space: pre;
  width: max-content;
  pointer-events: auto;
  cursor: default;
}
.letter,
i,
b,
.metal {
  display: inline-block;
}
.letter {
  animation: enter 0.88s var(--ease) backwards;
  animation-delay: calc(var(--i) * 27ms);
}
@keyframes enter {
  from {
    opacity: 0;
    transform: translate3d(0.2em, 0.45em, 0) rotateX(-90deg) rotateZ(7deg);
    filter: blur(8px);
  }
}
i {
  --lit: 0;
  font-style: normal;
  color: color-mix(in srgb, #f8f9ff, var(--accent) calc(100% * var(--lit)));
  transform: translateY(calc(-0.035em * var(--lit))) scaleY(calc(1 + var(--lit) * 0.11));
  transform-origin: bottom;
  transition:
    transform 0.32s var(--ease),
    color 0.35s;
}
b {
  position: relative;
  font-weight: inherit;
  animation: enter 1s 0.44s var(--ease) backwards;
  letter-spacing: -0.075em;
  margin-left: 0.035em;
  transform: skewX(-8deg);
}
.metal {
  color: var(--accent);
  background: linear-gradient(
    145deg,
    #0566ed 16%,
    #4aa9ff 29%,
    #def8ff 37%,
    #4daafc 43%,
    #006efa 57%,
    #79d6ff 70%,
    #0566ed 80%
  );
  background-size: 180% 170%;
  padding-right: 0.11em;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: polish 5.5s ease-in-out alternate infinite;
}
@keyframes polish {
  from {
    background-position: 12% 12%;
  }
  to {
    background-position: 86% 86%;
  }
}
svg {
  position: absolute;
  pointer-events: none;
  width: 156%;
  left: -20%;
  top: 10%;
  overflow: visible;
  filter: drop-shadow(0 0 6px #007bff88);
  transition: transform 0.65s var(--ease);
}
.spark {
  transform-box: fill-box;
  transform-origin: center;
  filter: drop-shadow(0 0 5px #72caff);
  animation: flare 3.6s ease-in-out infinite;
}
@keyframes flare {
  0%,
  100% {
    transform: scale(0.72);
  }
  55% {
    transform: scale(1.1) rotate(90deg);
  }
}
b:hover svg {
  transform: scale(1.16) rotate(-12deg);
}
@supports (animation-timeline: view()) {
  .line {
    animation: depart linear both;
    animation-timeline: --hero;
    animation-range: exit 0% exit 55%;
  }
  .line + .line {
    animation-name: depart-next;
  }
  @keyframes depart {
    to {
      opacity: 0;
      transform: translate3d(-30%, 18%, 0) rotate(-5deg);
    }
  }
  @keyframes depart-next {
    to {
      opacity: 0;
      transform: translate3d(62%, 65%, 0) rotate(4deg);
    }
  }
}
@media (max-width: 1000px) {
  h1 {
    font-size: min(11.85vw, 19svh);
  }
}
@media (max-width: 680px) {
  h1 {
    font-size: clamp(50px, min(20vw, 10.4svh), 95px);
    margin: 0 0 20px -0.04em;
  }
}
@media (max-width: 680px) and (max-height: 740px) {
  h1 {
    font-size: min(19vw, 9svh);
    margin-block: 0 16px;
  }
}
</style>
