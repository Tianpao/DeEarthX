<script setup lang="ts">
import { useRouter, useRoute } from 'vue-router';
import { useProductionProgress } from '@/composables/useProductionProgress';

const router = useRouter();
const route = useRoute();
const { store, done, failed, title, percent, progressLabel } = useProductionProgress();
</script>

<template>
    <Transition name="orb">
        <button v-if="store.showSteps && !done && route.path === '/'" :key="store.startTime" class="production-orb"
            :class="{ failed }"
            :aria-label="`${title}，${progressLabel}，查看详细进度`" @click="router.push('/production')">
            <svg class="orb-ring" viewBox="0 0 76 76" aria-hidden="true">
                <circle class="ring-track" cx="38" cy="38" r="36.5" />
                <circle class="ring-value" cx="38" cy="38" r="36.5" pathLength="100"
                    stroke-dasharray="100 100" :stroke-dashoffset="100 - percent" />
            </svg>
            <span class="orb-window">
                <span class="orb-percent">{{ progressLabel }}</span>
            </span>
        </button>
    </Transition>
</template>

<style scoped>
.production-orb { position: fixed; right: 28px; bottom: 28px; z-index: 80; width: 76px; height: 76px; border: 0; border-radius: 50%; background: var(--ant-color-bg-container); color: var(--ant-color-text); box-shadow: var(--ant-box-shadow-tertiary); cursor: pointer; display: grid; place-items: center; transition: box-shadow .3s, background .3s; -webkit-app-region: no-drag; }
.production-orb:hover { background: var(--ant-color-primary-bg); }
.production-orb:focus-visible { outline: 3px solid var(--ant-color-primary); outline-offset: 4px; }
.orb-ring { position: absolute; inset: 0; width: 76px; height: 76px; transform: rotate(-90deg); fill: none; stroke-width: 3; }
.ring-track { stroke: var(--ant-color-fill-secondary); }
.ring-value { stroke: var(--ant-color-primary); stroke-linecap: round; transition: stroke-dashoffset .7s cubic-bezier(.22,1,.36,1); }
.failed .ring-value { stroke: var(--ant-color-error); }
.orb-window { width: 54px; height: 40px; display: grid; place-items: center; overflow: hidden; }
.orb-percent { font-size: 16px; font-weight: 600; line-height: 40px; font-variant-numeric: tabular-nums; }
.failed { color: var(--ant-color-error); }
.orb-enter-active { transition: transform .65s cubic-bezier(.16,1,.3,1), opacity .45s; }
.orb-leave-active { transition: transform .3s ease, opacity .25s; }
.orb-enter-from, .orb-leave-to { transform: scale(.15); opacity: 0; }
@media (prefers-reduced-motion: reduce) { * { transition-duration: .01ms !important; } }
</style>
