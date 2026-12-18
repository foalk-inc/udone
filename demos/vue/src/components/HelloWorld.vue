<script setup lang="ts">
import { ref } from "vue";

defineProps<{ msg: string }>();

const count = ref<number>(0);
</script>

<template>
  <p>{{ msg }}</p>
  <button type="button" @click="count++">count is {{ count }}</button>
  <p class="hint">Edit <code>src/components/HelloWorld.vue</code> and save.</p>
</template>

<style scoped>
.hint {
  color: #888;
}
</style>
