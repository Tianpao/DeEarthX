import { computed } from 'vue';
import { useProgressStore } from '@/stores/progress';

export function useProductionProgress() {
    const store = useProgressStore();
    const done = computed(() => store.serverInstallInfo.status === 'completed');
    const failed = computed(() => store.serverInstallInfo.status === 'error');
    // Parse/extract/download, filter, install, complete.
    const step = computed(() => done.value ? 4 : store.currentStep <= 1 ? 1 : store.currentStep === 2 ? 2 : 3);
    const title = computed(() => failed.value ? '制作失败' : ['准备与下载', '筛选模组', '安装服务端', '制作完成'][step.value - 1]);
    const percent = computed(() => {
        if (done.value) return 100;
        // Stage-weighted overall progress; installation has no granular progress events.
        const value = step.value === 1 ? (store.currentStep === 0 ? 0 : (store.unzipProgress.percent + store.downloadProgress.percent) * 0.3)
            : step.value === 2 ? 60 + store.filterModsProgress.percent * 0.2
            : 80;
        return Math.round(Math.min(99, Math.max(0, Number.isFinite(value) ? value : 0)));
    });
    const progressLabel = computed(() => `${percent.value}%`);
    const detail = computed(() => failed.value ? store.serverInstallInfo.error
        : step.value === 2 ? store.filterModsInfo.modName
        : step.value === 1 ? (store.currentStep === 0 ? '解析整合包' : '解压文件 / 下载模组')
        : store.serverInstallInfo.message);
    return { store, done, failed, step, title, percent, progressLabel, detail };
}
