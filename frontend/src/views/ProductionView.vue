<script setup lang="ts">
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import { ArrowLeftOutlined, CloseOutlined } from '@antdv-next/icons';
import { useProductionProgress } from '@/composables/useProductionProgress';
import { useI18n } from 'vue-i18n';
import { packError } from '@/composables/useErrorHandler';
import ErrorDetails from '@/components/ErrorDetails.vue';

const router = useRouter();
const { t } = useI18n();
const { store, done, failed, step, title, percent, detail } = useProductionProgress();
function cancelFailedTask() {
    if (!failed.value) return;
    store.resetState();
    router.push('/');
}
const steps = [{ title: '准备' }, { title: '筛选' }, { title: '安装' }, { title: '完成' }];
const status = computed(() => failed.value ? 'exception' : done.value ? 'success' : 'normal');
const taskName = computed(() => store.serverInstallInfo.modpackName
    || store.getActualFilePath()?.split(/[/\\]/).pop() || '整合包');
const metadata = computed(() => [
    store.serverInstallInfo.minecraftVersion && `Minecraft ${store.serverInstallInfo.minecraftVersion}`,
    [store.serverInstallInfo.loaderType, store.serverInstallInfo.loaderVersion].filter(Boolean).join(' ')
].filter(Boolean));
const meters = computed(() => [
    { label: '解压文件', progress: store.unzipProgress },
    { label: '下载模组', progress: store.downloadProgress },
    { label: '筛选模组', progress: store.filterModsProgress }
].filter(item => item.progress.display));
</script>

<template>
    <div class="ui-page production-page">
        <div class="ui-container">
            <section class="tw:overflow-hidden tw:rounded-xl tw:border tw:border-solid tw:border-[var(--ant-color-border-secondary)] tw:bg-[var(--ant-color-bg-container)]">
            <header class="tw:flex tw:items-center tw:justify-between tw:gap-4 tw:px-6 tw:pt-5 tw:sm:px-8">
                <div class="tw:!-ml-2 tw:flex tw:items-center tw:gap-1">
                    <a-button type="text" aria-label="返回主页" @click="router.push('/')">
                        <template #icon><ArrowLeftOutlined /></template>
                    </a-button>
                    <a-tooltip v-if="failed" title="取消制作">
                        <a-button type="text" aria-label="取消制作" @click="cancelFailedTask">
                            <template #icon><CloseOutlined /></template>
                        </a-button>
                    </a-tooltip>
                </div>
                <a-tag v-if="store.showSteps" :color="failed ? 'error' : done ? 'success' : undefined" :bordered="false" class="tw:!m-0"
                    :class="!done && !failed ? 'task-status tw:!bg-[var(--ant-color-primary-bg)] tw:!text-[var(--ant-color-primary-text)]' : ''">
                    {{ failed ? '已停止' : done ? '已完成' : '制作中' }}
                </a-tag>
            </header>

            <template v-if="store.showSteps">
                <div class="tw:px-6 tw:pt-3 tw:pb-6 tw:sm:px-8 tw:sm:pb-8">
                    <div class="tw:flex tw:flex-col tw:gap-6">
                        <div class="tw:min-w-0 tw:flex-1">
                            <h1 class="task-name tw:text-center" :title="taskName">{{ taskName }}</h1>
                            <div v-if="metadata.length" class="tw:mt-2 tw:flex tw:flex-wrap tw:justify-center tw:gap-2">
                                <span v-for="item in metadata" :key="item" class="tw:rounded-full tw:bg-[var(--ant-color-fill-quaternary)] tw:px-2 tw:py-0.5 tw:text-xs tw:text-[var(--ant-color-text-secondary)]">{{ item }}</span>
                            </div>
                        </div>
                        <div v-if="!done && !failed && step < 3" class="tw:w-full tw:space-y-3">
                            <div v-for="meter in meters" :key="meter.label" class="task-meter">
                                <span class="meter-label">{{ meter.label }}</span>
                                <a-progress class="tw:!m-0 tw:min-w-0 tw:flex-1" :percent="meter.progress.percent" :status="meter.progress.status"
                                    :show-info="false" :stroke-width="6" :stroke-color="meter.progress.status === 'exception' ? 'var(--ant-color-error)' : 'var(--ant-color-primary)'" rail-color="var(--ant-color-fill-secondary)" />
                                <span class="meter-value">{{ meter.progress.percent }}%</span>
                            </div>
                        </div>
                    </div>

                    <div class="tw:mt-9 tw:text-sm tw:font-medium tw:text-[var(--ant-color-text-secondary)]">{{ title }}</div>
                    <div class="tw:mt-3 tw:flex tw:items-center tw:gap-3">
                        <a-progress class="tw:!m-0 tw:min-w-0 tw:flex-1" :percent="percent" :status="status" :show-info="false" :stroke-width="6"
                            :stroke-color="failed ? 'var(--ant-color-error)' : 'var(--ant-color-primary)'" rail-color="var(--ant-color-fill-secondary)" />
                        <span class="tw:w-10 tw:shrink-0 tw:text-right tw:text-sm tw:tabular-nums"
                            :class="failed ? 'tw:text-[var(--ant-color-error)]' : 'tw:text-[var(--ant-color-text-secondary)]'">{{ percent }}%</span>
                    </div>

                    <div class="tw:mt-7">
                        <a-steps class="task-steps" :responsive="false" :current="step - 1" :items="steps" size="small" :status="failed ? 'error' : done ? 'finish' : 'process'" />
                    </div>
                </div>

                <div v-if="done || failed || (step === 3 && detail) || store.filterModsInfo.status === 'error'" class="tw:border-t tw:border-solid tw:border-[var(--ant-color-border-secondary)] tw:px-6 tw:py-6 tw:sm:px-8">
                    <p v-if="!done && !failed && step === 3 && detail" class="tw:m-0 tw:truncate tw:text-xs tw:text-[var(--ant-color-text-secondary)]" :title="detail">{{ detail }}</p>
                    <div v-if="done" class="tw:flex tw:flex-wrap tw:items-center tw:justify-between tw:gap-2 tw:text-xs tw:text-[var(--ant-color-text-secondary)]">
                        <span v-if="store.filterModsInfo.status === 'completed'">已筛选 {{ store.filterModsInfo.filteredCount }} 个客户端模组</span>
                        <span class="tw:tabular-nums">耗时 {{ (store.serverInstallInfo.duration / 1000).toFixed(1) }}s</span>
                    </div>
                    <div v-if="done && store.serverInstallInfo.installPath" class="tw:mt-3 tw:break-all tw:text-xs">
                        <a-typography-text copyable type="secondary" class="tw:!text-xs">{{ store.serverInstallInfo.installPath }}</a-typography-text>
                    </div>
                    <a-alert v-if="failed" type="error" show-icon>
                        <template #title><ErrorDetails v-bind="packError(store.serverInstallInfo.error)" /></template>
                    </a-alert>
                    <a-alert v-if="store.filterModsInfo.status === 'error'" class="tw:mt-3" type="warning" show-icon>
                        <template #title><ErrorDetails :title="t('home.filter_mods_error')" :description="store.filterModsInfo.error" /></template>
                    </a-alert>
                </div>
            </template>

            <div v-else class="tw:px-6 tw:py-20">
                <a-empty description="暂无制作任务">
                    <a-button type="primary" @click="router.push('/')">选择整合包</a-button>
                </a-empty>
            </div>
            </section>
        </div>
    </div>
</template>

<style scoped>
.task-name {
    margin: 0;
    font-size: clamp(18px, 2vw, 22px);
    font-weight: 600;
    line-height: 1.5;
    overflow-wrap: anywhere;
}
.task-status { border-radius: 999px; padding: 3px 12px; }
.task-meter {
    display: grid;
    grid-template-columns: 88px minmax(0, 1fr) 48px;
    align-items: center;
    gap: 16px;
}
.meter-label, .meter-value { font-size: 13px; color: var(--ant-color-text-secondary); }
.meter-value { text-align: right; font-variant-numeric: tabular-nums; }
.task-steps :deep(.ant-steps-item-title) { white-space: nowrap; }
@media (max-width: 600px) {
    .production-page { padding-inline: 16px; }
    .task-meter { grid-template-columns: 64px minmax(0, 1fr) 40px; gap: 8px; }
    .task-steps :deep(.ant-steps-item) { padding-inline-start: 4px; }
    .task-steps :deep(.ant-steps-item-title) { font-size: 12px; }
}
@media (max-width: 420px) {
    .task-meter { grid-template-columns: minmax(0, 1fr) 40px; row-gap: 2px; }
    .task-meter :deep(.ant-progress) { grid-row: 2; grid-column: 1 / -1; }
    .task-steps :deep(.ant-steps-item-wrapper) { flex-direction: column; align-items: center; gap: 4px; }
    .task-steps :deep(.ant-steps-item-rail) { margin-inline-start: 4px; }
}
</style>
