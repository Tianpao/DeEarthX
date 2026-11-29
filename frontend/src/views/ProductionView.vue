<script setup lang="ts">
import { useRouter } from 'vue-router';
import { ArrowLeftOutlined, CheckOutlined } from '@ant-design/icons-vue';
import { useProductionProgress } from '@/composables/useProductionProgress';

const router = useRouter();
const { store, done, failed, step, title, progressLabel, detail } = useProductionProgress();
const steps = ['准备与下载', '筛选模组', '安装服务端', '完成'];
</script>

<template>
    <div class="production-page">
        <button class="back-button" @click="router.push('/')"><ArrowLeftOutlined /> 返回</button>
        <main v-if="store.showSteps" class="production-content">
            <div class="production-heading">
                <span class="eyebrow">制作进度</span>
                <h1>{{ title }}</h1>
                <p>{{ store.serverInstallInfo.modpackName }}</p>
            </div>
            <div class="stage-list">
                <div v-for="(label, index) in steps" :key="label" class="stage" :class="{ active: step === index + 1, passed: step > index + 1 || done }">
                    <span class="stage-dot"><CheckOutlined v-if="step > index + 1 || done" /><template v-else>{{ index + 1 }}</template></span>
                    <span>{{ label }}</span>
                </div>
            </div>
            <section class="progress-card">
                <div class="card-heading"><h2>{{ title }}</h2><span>{{ done ? '100%' : progressLabel }}</span></div>
                <p class="current-detail">{{ detail }}</p>
                <template v-if="store.unzipProgress.display || store.downloadProgress.display">
                    <div class="meter-label">解压文件</div><a-progress :percent="store.unzipProgress.percent" :status="store.unzipProgress.status" stroke-color="#22b592" />
                    <div class="meter-label">下载模组</div><a-progress :percent="store.downloadProgress.percent" :status="store.downloadProgress.status" stroke-color="#22b592" />
                </template>
                <template v-if="store.filterModsProgress.display">
                    <a-progress :percent="store.filterModsProgress.percent" :status="store.filterModsProgress.status" stroke-color="#22b592" />
                    <p>模组总数 {{ store.filterModsInfo.totalMods }}</p>
                </template>
                <div v-if="step === 3 && !failed" class="installation-pulse"><span></span> 正在安装，请稍候</div>
                <div v-if="done" class="completed-line"><CheckOutlined /> 制作完成 · {{ (store.serverInstallInfo.duration / 1000).toFixed(1) }}s</div>
                <p v-if="done" class="install-path">{{ store.serverInstallInfo.installPath }}</p>
                <p v-if="failed" class="error-line">{{ store.serverInstallInfo.error }}</p>
                <div v-if="store.filterModsInfo.status === 'completed'" class="filter-summary">筛选出 {{ store.filterModsInfo.filteredCount }} 个客户端模组，已移动 {{ store.filterModsInfo.movedCount }} 个</div>
                <p v-if="store.filterModsInfo.status === 'error'" class="error-line">筛选警告：{{ store.filterModsInfo.error }}</p>
            </section>
        </main>
        <div v-else class="empty-progress">暂无制作任务</div>
    </div>
</template>

<style scoped>
.production-page { padding: 28px 32px; overflow-y: auto; color: #243d38; }
.back-button { border: 0; background: transparent; display: flex; align-items: center; gap: 9px; color: #657c76; cursor: pointer; padding: 6px 0; font-size: 14px; }
.back-button:hover { color: #149e80; }
.production-content { max-width: 760px; margin: 28px auto; }
.eyebrow { color: #149e80; font-size: 12px; letter-spacing: .14em; }
.production-heading h1 { margin: 10px 0 6px; font-size: 30px; font-weight: 650; }
.production-heading p { color: #7b8e89; overflow-wrap: anywhere; }
.stage-list { display: flex; justify-content: space-between; gap: 12px; margin: 30px 0; }
.stage { display: flex; align-items: center; gap: 9px; color: #8d9c98; font-size: 13px; }
.stage-dot { width: 28px; height: 28px; border-radius: 50%; display: grid; place-items: center; background: #e7eeeb; font-size: 12px; }
.stage.active { color: #149e80; font-weight: 600; }
.stage.active .stage-dot { background: #149e80; color: white; box-shadow: 0 0 0 5px #149e8010; }
.stage.passed { color: #149e80; }.stage.passed .stage-dot { background: #dcf5ec; }
.progress-card { padding: 28px; background: #ffffffdf; border: 1px solid #ffffff; border-radius: 20px; box-shadow: 0 8px 32px #294c3e06; }
.card-heading { display: flex; align-items: center; justify-content: space-between; }.card-heading h2 { margin: 0; font-size: 17px; }.card-heading > span { color: #149e80; font-variant-numeric: tabular-nums; }
.current-detail { color: #7b8e89; margin: 12px 0 24px; overflow-wrap: anywhere; }
.meter-label { margin-top: 16px; font-size: 13px; color: #657c76; }
.filter-summary { margin-top: 24px; padding-top: 18px; border-top: 1px solid #edf2ef; color: #657c76; font-size: 13px; }
.completed-line { color: #149e80; display: flex; align-items: center; gap: 8px; }.install-path { margin-top: 16px; overflow-wrap: anywhere; user-select: text; color: #657c76; }
.error-line { color: #dc5b5b; overflow-wrap: anywhere; }.empty-progress { text-align: center; margin-top: 100px; color: #7b8e89; }
.installation-pulse { display: flex; align-items: center; gap: 10px; color: #657c76; }.installation-pulse span { width: 8px; height: 8px; background: #22b592; border-radius: 50%; animation: pulse 1.6s ease-in-out infinite; }
@keyframes pulse { 50% { opacity: .3; } }
@media (max-width: 700px) { .stage-list { flex-wrap: wrap; }.stage { width: 44%; }.production-page { padding: 20px; } }
</style>
