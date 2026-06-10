<script setup lang="ts">
defineProps<{ title?: string }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <div class="row between" v-if="title">
        <h3>{{ title }}</h3>
        <button class="icon-btn" @click="emit('close')">✕</button>
      </div>
      <slot />
    </div>
  </div>
</template>
