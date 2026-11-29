import { onMounted, onUnmounted } from 'vue';
import { storeToRefs } from 'pinia';
import { message } from 'ant-design-vue';
import { useI18n } from 'vue-i18n';
import { Events } from '@wailsio/runtime';
import { useProgressStore } from '@/stores/progress';
import { useErrorHandler } from '@/composables/useErrorHandler';
import * as ModpackService from '&/dex/backend/services/modpackservice';
import { useDeearthStore } from '@/stores/deearth';

export function useTaskProcessor() {
    const { t } = useI18n();
    const store = useProgressStore();
    let starting = false;
    async function handleStartProcess() {
        if (starting || store.isProcessing) return;
        starting = true;
        try {
            await store.checkJava();
            if (store.selectedMode === 'server' && !store.javaAvailable) {
                message.warning('未检测到本机java环境 请安装java');
                return;
            }
            const actualPath = store.getActualFilePath();
            if (!actualPath) {
                message.warning(t('home.please_select_file'));
                return;
            }
            store.startTask();
            try {
                await ModpackService.ProcessModpackFromPath(
                    actualPath, store.selectedMode, store.selectedMode === 'server' ? store.selectedTemplate : '0'
                );
            } catch (error: any) {
                console.error('Failed to start modpack processing:', error);
                message.error(t('home.request_failed'));
                store.resetState();
            }
        } finally {
            starting = false;
        }
    }

    return {
        ...storeToRefs(store),
        modeOptions: store.modeOptions,
        stepItems: store.stepItems,
        setDroppedFilePath: store.setDroppedFilePath,
        clearDroppedFilePath: store.clearDroppedFilePath,
        handleModeSelect: store.handleModeSelect,
        loadTemplates: store.loadTemplates,
        openTemplateModal: store.openTemplateModal,
        selectTemplate: store.selectTemplate,
        handleStartProcess
    };
}

// App owns subscriptions so route changes cannot drop task events.
export function useTaskEvents() {
    const store = useProgressStore();
    const deearth = useDeearthStore();
    const { t } = useI18n();
    const { handleError } = useErrorHandler();
    const cleanups: (() => void)[] = [];
    onMounted(() => {
        void store.checkJava();
        cleanups.push(Events.On('modcheck_progress', (event: any) => {
            if (deearth.checking) deearth.updateProgress(event.data);
        }));
        cleanups.push(Events.On('pack_filter_error', (event: any) => {
            store.handleFilterModsError(event.data);
            message.warning(event.data.error);
        }));
        // --- Modpack processing events (replace Socket.IO listeners) ---

        cleanups.push(Events.On('pack_start', (event: any) => {
            const data = event.data;
            store.handleServerInstallStart(data);
        }));

        cleanups.push(Events.On('pack_step', (event: any) => {
            const data = event.data;
            store.handleServerInstallStep(data);
            // Map the orchestrator's step index to the UI's step indicator
            // Steps: 1=parse, 2=extract+download, 3=filter, 4=install, 5=complete
            if (data.stepIndex >= 1 && data.stepIndex <= 5) {
                store.currentStep = data.stepIndex - 1;
            }
        }));

        cleanups.push(Events.On('pack_progress', (event: any) => {
            const data = event.data;
            if (data.step === '解压 overrides') {
                store.updateUnzipProgress({ current: data.progress, total: 100 });
            }
        }));

        cleanups.push(Events.On('pack_download_progress', (event: any) => {
            const data = event.data;
            store.updateDownloadProgress({ index: data.completed, total: data.total });
        }));

        cleanups.push(Events.On('pack_filter_start', (event: any) => {
            store.handleFilterModsStart(event.data);
        }));

        cleanups.push(Events.On('pack_filter_progress', (event: any) => {
            store.handleFilterModsProgress(event.data);
        }));

        cleanups.push(Events.On('pack_filter_complete', (event: any) => {
            const data = event.data;
            store.handleFilterModsComplete(data);
            const timeSpent = Math.round((data.duration || 0) / 1000);
            message.success(t('home.filter_mods_completed', {
                filtered: data.filteredCount,
                moved: data.movedCount
            }) + ` ${t('home.server_install_duration')}: ${timeSpent}s`);
        }));

        cleanups.push(Events.On('pack_complete', (event: any) => {
            const data = event.data;
            store.handleServerInstallComplete(data);

            const time = Math.round((data.duration || 0) / 1000);
            if (store.selectedMode === 'server') {
                message.success(t('home.server_install_completed') + ` ${t('home.server_install_duration')}: ${time}s`);
            } else {
                message.success(t('home.production_complete', { time }));
            }

            store.completeTask();

        }));

        cleanups.push(Events.On('pack_error', (event: any) => {
            handleError(event.data?.error || 'Unknown error');
            store.handleServerInstallError(event.data);
            store.completeTask();
        }));

        cleanups.push(Events.On('filter_mods_start', (event: any) => {
            store.handleFilterModsStart(event.data);
        }));

        cleanups.push(Events.On('filter_mods_progress', (event: any) => {
            store.handleFilterModsProgress(event.data);
        }));

        cleanups.push(Events.On('filter_mods_complete', (event: any) => {
            store.handleFilterModsComplete(event.data);
        }));

        cleanups.push(Events.On('filter_mods_error', (event: any) => {
            store.handleFilterModsError(event.data);
        }));
    });

    onUnmounted(() => {
        cleanups.forEach(fn => fn());
        cleanups.length = 0;
    });
}
