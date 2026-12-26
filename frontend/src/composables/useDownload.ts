import { onMounted, onUnmounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { storeToRefs } from 'pinia';
import { useDownloadStore } from '@/stores/download';
import { errorText, notifyError } from '@/composables/useErrorHandler';
import { Events } from '@wailsio/runtime';
import * as DownloadService from '&/dex/backend/wails/downloadservice';
import {
  ServerInstallComplete,
  ServerInstallError,
  ServerInstallProgress,
  ServerInstallStart,
  ServerInstallStep,
} from '&/events';

export function useDownload() {
  const { t } = useI18n();
  const store = useDownloadStore();

  const {
    mcVersions, selectedMcVersion, loadingMcVersions,
    availableLoaders, selectedLoader, directDownload,
    loaderVersions, selectedLoaderVersion, loadingLoaderVersions, loaderVersionsError,
    canInstall,
    autoInstall, installPath,
    installing, installCompleted,
    serverInstallProgress, serverInstallInfo
  } = storeToRefs(store);

  function startInstall() {
    if (!store.canInstall) return;

    store.startInstall();

    // Call Wails binding directly — no Socket.IO needed
    DownloadService.StartInstall(
      selectedLoader.value,
      selectedMcVersion.value,
      selectedLoaderVersion.value,
      !directDownload.value && autoInstall.value
    ).catch(error => {
      store.handleServerInstallError(errorText(error) || t('download.install_error'));
    });
  }

  async function openInstallFolder() {
    if (!installCompleted.value || !installPath.value) return;
    const completedTask = serverInstallInfo.value;
    try {
      await DownloadService.OpenInstallFolder(installPath.value);
      setTimeout(() => {
        if (installCompleted.value && serverInstallInfo.value === completedTask) {
          store.resetState();
        }
      }, 3000);
    } catch (error) {
      notifyError(t('download.open_folder_failed'), error);
    }
  }

  function resetState() {
    store.resetState();
  }

  onMounted(() => {
    store.checkAndRestoreState();
    if (store.mcVersions.length === 0) {
      store.fetchMcVersions();
      store.fetchForgePromos();
    }
  });

  onMounted(store.fetchServerVersions);

  return {
    mcVersions, selectedMcVersion, loadingMcVersions,
    availableLoaders, selectedLoader, directDownload,
    loaderVersions, selectedLoaderVersion, loadingLoaderVersions, loaderVersionsError,
    autoInstall, installPath,
    installing, installCompleted,
    serverInstallProgress, serverInstallInfo,
    handleMcVersionChange: store.handleMcVersionChange,
    fetchLoaderVersions: store.fetchLoaderVersions,
    getForgeBadge: store.getForgeBadge,
    canInstall,
    startInstall, openInstallFolder, resetState
  };
}

export function useDownloadEvents() {
  const store = useDownloadStore();
  const { t } = useI18n();
  const cleanups: (() => void)[] = [];
  onMounted(() => {
    store.checkAndRestoreState();

    // Set up Wails event listeners
    cleanups.push(Events.On(ServerInstallStart, (event) => {
      store.handleServerInstallStart(event.data);
    }));

    cleanups.push(Events.On(ServerInstallStep, (event) => {
      store.handleServerInstallStep(event.data);
    }));

    cleanups.push(Events.On(ServerInstallProgress, (event) => {
      store.handleServerInstallProgress(event.data);
    }));

    cleanups.push(Events.On(ServerInstallComplete, (event) => {
      store.handleServerInstallComplete(event.data);
    }));

    cleanups.push(Events.On(ServerInstallError, (event) => {
      store.handleServerInstallError(event.data?.error || t('download.install_error'));
    }));
  });

  onUnmounted(() => {
    // Clean up event listeners
    cleanups.forEach(fn => fn());
    cleanups.length = 0;
  });
}
