<script lang="ts">
  let { height = 16 }: { height?: number } = $props();
</script>

<svg
  xmlns="http://www.w3.org/2000/svg"
  viewBox="0 0 212 28"
  {height}
  width={Math.round((212 / 28) * height)}
  fill="currentColor"
  aria-hidden="true"
  class="aeterna-wordmark"
>
  <path d="M16.5 2L4.2 26h4.2l3.1-6.2h10.2l3.1 6.2h4.4L16.5 2zm-3.2 14.4l3.3-6.8 3.3 6.8h-6.6z" />
  <path d="M35.5 2v24h19.8v-3.4H39.7v-7.2h13.6v-3.2H39.7V5.4h15.2V2H35.5z" />
  <path d="M61 2v3.4h9.4V26h4.2V5.4H84V2H61z" />
  <path d="M90.5 2v24h19.8v-3.4H94.7v-7.2h13.6v-3.2H94.7V5.4h15.2V2H90.5z" />
  <path d="M119.5 2v24h4.2v-9.4h6.8l5.8 9.4h4.9l-6.3-10.1c3.2-1 5.2-3.4 5.2-6.8 0-4.4-3.3-7.1-8.7-7.1h-11.9zm4.2 3.3h7.3c3 0 4.8 1.4 4.8 3.9 0 2.5-1.8 4-4.8 4h-7.3V5.3z" />
  <path d="M150.5 2v24h4.1V9.6l13.7 16.4h4.1V2h-4.1v16.1L154.8 2h-4.3z" />
  <path d="M194.5 2L182.2 26h4.2l3.1-6.2h10.2l3.1 6.2h4.4L194.5 2zm-3.2 14.4l3.3-6.8 3.3 6.8h-6.6z" />
</svg>

<style>
  .aeterna-wordmark {
    display: block;
    flex-shrink: 0;
  }
</style>
