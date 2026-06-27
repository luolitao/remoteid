<template>
  <div id="splitter" title="Drag to resize" @mousedown="startResize"></div>
</template>

<script setup>
import { ref } from 'vue'

const props = defineProps({
  width: { type: Number, default: 350 },
})
const emit = defineEmits(['update:width'])

let isResizing = false

const startResize = (e) => {
  isResizing = true
  document.body.style.userSelect = 'none'
  document.body.style.cursor = 'ew-resize'
  document.addEventListener('mousemove', doResize)
  document.addEventListener('mouseup', stopResize)
  e.preventDefault()
}

const doResize = (e) => {
  if (!isResizing) return
  const newWidth = Math.max(250, Math.min(600, window.innerWidth - e.clientX - 6))
  emit('update:width', newWidth)
}

const stopResize = (e) => {
  if (!isResizing) return
  isResizing = false
  document.body.style.userSelect = ''
  document.body.style.cursor = ''
  document.removeEventListener('mousemove', doResize)
  document.removeEventListener('mouseup', stopResize)
  e?.preventDefault()
}
</script>

<style scoped>
#splitter {
  flex-shrink: 0;
  width: 6px;
  background: var(--BGCOLOR2, #ccc);
  cursor: ew-resize;
  position: relative;
  z-index: 1000;
  padding: 0 4px;
  background-clip: content-box;
  transition: background 0.2s;
}
#splitter:hover {
  background: var(--ACCENT, #3182ce);
}
</style>