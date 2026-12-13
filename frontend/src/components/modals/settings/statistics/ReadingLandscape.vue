<template>
  <svg
    viewBox="0 0 600 120"
    preserveAspectRatio="xMaxYMid slice"
    class="reading-landscape"
    aria-hidden="true"
    focusable="false"
  >
    <!-- Sunlight and high cloud -->
    <circle cx="405" cy="56" r="52" fill="var(--sun)" opacity=".08" />
    <circle cx="405" cy="56" r="35" fill="var(--sun)" opacity=".13" />
    <circle cx="405" cy="56" r="22" fill="var(--sun)" />
    <path
      fill="var(--mist)"
      opacity=".6"
      d="M130 31h66q6-8 16-4 13-16 30 1h14l5 3h45ZM324 48h26q7-7 12-4 12-13 21 1h23l8 3ZM484 21h30q10-11 22-3h25l11 3Z"
    />
    <!-- Two receding shorelines and a sheltered bay -->
    <g fill="var(--ridge)">
      <path
        opacity=".2"
        d="M0 47 88 38l44 15 43-16 67 26 66-13 32 6 24-2 58 17 74-22 38 4 66-19v58H0Z"
      />
      <path
        opacity=".36"
        d="M0 50 74 34l55 16 36 11 47-7 42 9 22-1 68 18 48-7 47 4 76-19 34 3 51-22v49H0Z"
      />
    </g>
    <path fill="var(--water)" d="M0 82h600v38H0Z" />
    <path
      fill="var(--mist)"
      opacity=".55"
      d="M102 82h465l-344 2ZM283 93h75l-62 1ZM299 105h91l-53 1Z"
    />
    <path
      fill="var(--sun)"
      opacity=".8"
      d="M374 84h61l-29 2ZM387 88h35l-5 1h-23ZM396 92h24l-21 1ZM399 96h12l-7 1Z"
    />
    <path fill="var(--lake-ink)" opacity=".56" d="M0 43 98 53l19 12 38-3 16 4 12-1 97 20 30 3H0Z" />
    <path fill="var(--lake-ink)" opacity=".8" d="M0 69 Q112 52 255 94L164 96l54 5 34 3 44 16H0Z" />
    <!-- Lighthouse and pines -->
    <g fill="var(--lake-ink)">
      <path opacity=".72" d="M600 55 556 72l-17-1-56 19-33 1-12 4h162Z" />
      <path d="M600 67 576 78l-36-4-27 6-11-1-23 11-8 12-35 4-25 14h189Z" />
      <path d="M521 48h13l4 32h-22Z" />
      <path fill="var(--mist)" d="M522 49h8l1 29-13 2Z" />
      <path d="M519 58h14l1 6h-15ZM519 45h17v4h-17ZM522 36h11v9h-11ZM519 36l8-7v-5h1v5l8 7Z" />
      <path fill="var(--sun)" d="M523 37h8v7h-8Z" />
      <path fill="var(--sun)" opacity=".24" d="M523 38 430 28v26l93-11Z" />
      <path
        d="M552 51l-6 14h3l-6 10h17l-6-10h3ZM567 39l-8 19h4l-9 15h4l-5 8h28l-10-18h4ZM592 30l-10 25h4l-11 20h28Z"
      />
    </g>
    <path
      d="M307 29q6-1 10 4 3-6 10-6m9 8q4 0 6 3 2-4 7-4m-4-15q4 0 7 3 3-5 9-5"
      fill="none"
      stroke="var(--lake-ink)"
      stroke-width="1.4"
      stroke-linecap="round"
    />
  </svg>
</template>

<style scoped>
.reading-landscape {
  --sun: #ffdf94;
  --mist: white;
  --ridge: color-mix(in srgb, var(--accent-color) 74%, var(--accent-companion));
  --water: color-mix(in srgb, var(--accent-companion) 26%, var(--ui-tint));
  --lake-ink: color-mix(in srgb, var(--accent-fill) 44%, #162f49);
  position: absolute;
  inset: 0 0 0 auto;
  width: min(100%, 37.5rem);
  height: 100%;
  mask-image: linear-gradient(102deg, transparent 5%, rgb(0 0 0 / 20%) 20%, black 52%);
  pointer-events: none;
}

@container settings-pane (max-width: 36rem) {
  .reading-landscape {
    mask-image: linear-gradient(to right, transparent 29%, black 56%);
  }
}

.dark-mode .reading-landscape {
  --sun: #fff1ce;
  --mist: color-mix(in srgb, var(--accent-color) 48%, white);
  --lake-ink: color-mix(in srgb, var(--accent-fill) 26%, #080f20);
}
</style>
