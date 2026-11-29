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
        if (step.value === 1) return store.currentStep === 0 ? 0 : Math.round((store.unzipProgress.percent + store.downloadProgress.percent) / 2);
        if (step.value === 2) return store.filterModsProgress.percent;
        // Installation currently only reports its stage, not a measurable percentage.
        return 0;
    });
    const progressLabel = computed(() => failed.value ? '已停止' : step.value === 3 && !done.value ? '安装中' : `${percent.value}%`);
    const detail = computed(() => failed.value ? store.serverInstallInfo.error
        : step.value === 2 ? store.filterModsInfo.modName
        : step.value === 1 ? (store.currentStep === 0 ? '解析整合包' : '解压文件 / 下载模组')
        : store.serverInstallInfo.message);
    return { store, done, failed, step, title, percent, progressLabel, detail };
}
