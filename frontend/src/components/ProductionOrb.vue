<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useProductionProgress } from '@/composables/useProductionProgress';

const router = useRouter();
const route = useRoute();
const { store, done, failed, step, title, percent, progressLabel } = useProductionProgress();
const showPercent = ref(false);
let timer: ReturnType<typeof setInterval> | undefined;
function stopTimer() { if (timer) clearInterval(timer); timer = undefined; }
watch(() => store.showSteps && store.isProcessing, active => {
    stopTimer();
    showPercent.value = false;
    if (active) timer = setInterval(() => { showPercent.value = !showPercent.value; }, 5000);
}, { immediate: true });
onUnmounted(stopTimer);
</script>

<template>
    <Transition name="orb">
        <button v-if="store.showSteps && route.path !== '/production'" :key="store.startTime" class="production-orb"
            :class="{ done, failed, installing: step === 3 && !done && !failed }"
            :aria-label="`${title}，${progressLabel}，查看详细进度`" @click="router.push('/production')">
            <svg class="orb-ring" viewBox="0 0 72 72" aria-hidden="true">
                <circle class="ring-track" cx="36" cy="36" r="31" />
                <circle class="ring-value" cx="36" cy="36" r="31" pathLength="100"
                    :stroke-dasharray="step === 3 && !done && !failed ? '24 76' : '100 100'"
                    :stroke-dashoffset="step === 3 && !done && !failed ? 0 : 100 - percent" />
            </svg>
            <span class="orb-window">
                <Transition name="slide-down" mode="out-in">
                    <svg v-if="done" key="done" class="orb-check" viewBox="0 0 32 32" aria-label="完成">
                        <path d="M7 16.5 13 22 25 10" />
                    </svg>
                    <span v-else-if="failed" key="failed" class="orb-number">!</span>
                    <span v-else-if="showPercent" key="percent" class="orb-percent">{{ progressLabel }}</span>
                    <span v-else key="step" class="orb-number">{{ step }}</span>
                </Transition>
            </span>
        </button>
    </Transition>
</template>

<style scoped>
.production-orb { position: fixed; right: 28px; bottom: 28px; z-index: 80; width: 76px; height: 76px; border: 0; border-radius: 50%; background: rgba(255,255,255,.96); color: #149e80; box-shadow: 0 8px 32px #176c6030, 0 2px 6px #176c6010; cursor: pointer; display: grid; place-items: center; transition: box-shadow .3s, background .3s; -webkit-app-region: no-drag; }
.production-orb:hover { box-shadow: 0 12px 40px #176c6045; background: #fff; }
.production-orb:focus-visible { outline: 3px solid #67eac3; outline-offset: 4px; }
.orb-ring { position: absolute; inset: 2px; width: 72px; height: 72px; transform: rotate(-90deg); fill: none; stroke-width: 3; }
.ring-track { stroke: #e6f3ef; }
.ring-value { stroke: currentColor; stroke-linecap: round; transition: stroke-dashoffset .7s cubic-bezier(.22,1,.36,1); }
.installing .orb-ring { animation: orbit 2.5s linear infinite; }
.orb-window { width: 54px; height: 40px; display: grid; place-items: center; overflow: hidden; }
.orb-number { font-size: 29px; font-weight: 600; font-variant-numeric: tabular-nums; line-height: 40px; }
.orb-percent { font-size: 16px; font-weight: 600; line-height: 40px; font-variant-numeric: tabular-nums; }
.orb-check { width: 34px; height: 34px; fill: none; stroke: currentColor; stroke-width: 2.8; stroke-linecap: round; stroke-linejoin: round; }
.orb-check path { stroke-dasharray: 32; stroke-dashoffset: 32; animation: check .55s .15s cubic-bezier(.22,1,.36,1) forwards; }
.failed { color: #e25858; }
.orb-enter-active { transition: transform .65s cubic-bezier(.16,1,.3,1), opacity .45s; }
.orb-leave-active { transition: transform .3s ease, opacity .25s; }
.orb-enter-from, .orb-leave-to { transform: scale(.15); opacity: 0; }
.slide-down-enter-active, .slide-down-leave-active { transition: transform .35s cubic-bezier(.22,1,.36,1), opacity .25s; }
.slide-down-enter-from { transform: translateY(-36px); opacity: 0; }
.slide-down-leave-to { transform: translateY(36px); opacity: 0; }
@keyframes orbit { to { transform: rotate(270deg); } }
@keyframes check { to { stroke-dashoffset: 0; } }
@media (prefers-reduced-motion: reduce) { *, .orb-check path { animation-duration: .01ms !important; transition-duration: .01ms !important; } }
</style>
