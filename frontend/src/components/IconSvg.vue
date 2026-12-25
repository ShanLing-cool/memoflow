<script setup lang="ts">
import { computed } from 'vue'
import { resolveIconComponent } from '@/data/icons'

const props = withDefaults(
  defineProps<{
    name: string
    size?: number
  }>(),
  { size: 14 }
)

const iconComponent = computed(() => resolveIconComponent(props.name))
</script>

<template>
  <component :is="iconComponent" :size="size" class="inline-block shrink-0" />
</template>
