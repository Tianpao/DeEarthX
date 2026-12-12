import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { MinecraftVersion, LoaderVersion, ProgressStatus, ServerInstallInfo } from '@/types/progress';
import * as DownloadService from '&/dex/backend/services/downloadservice';
import { errorText } from '@/composables/useErrorHandler';

function compareVersion(a: string, b: string): number {
  const pa = a.split('.').map(Number);
  const pb = b.split('.').map(Number);
  for (let i = 0; i < Math.max(pa.length, pb.length); i++) {
    const va = pa[i] || 0;
    const vb = pb[i] || 0;
    if (va < vb) return -1;
    if (va > vb) return 1;
  }
  return 0;
}

function isVersionLessThan(a: string, b: string): boolean {
  return compareVersion(a, b) < 0;
}

const SPECIAL_FORGE_VERSIONS = ['1.16.5', '1.18.2', '1.19.2', '1.20.1'];
const SERVER_PROJECTS = ['paper', 'purpur', 'folia'] as const;
type ServerProject = typeof SERVER_PROJECTS[number];

function isServerProject(loader: string): loader is ServerProject {
  return SERVER_PROJECTS.some(project => project === loader);
}

function getAvailableLoaders(mcVersion: string): string[] {
  if (isVersionLessThan(mcVersion, '1.2.2')) return [];
  const loaders: string[] = ['forge'];
  if (!isVersionLessThan(mcVersion, '1.14')) loaders.push('fabric');
  if (!isVersionLessThan(mcVersion, '1.20.1')) loaders.push('neoforge');
  return loaders;
}

function getDefaultLoader(mcVersion: string, available: string[]): string {
  if (available.length === 0) return '';
  if (available.length === 1) return available[0];
  if (SPECIAL_FORGE_VERSIONS.includes(mcVersion) || isVersionLessThan(mcVersion, '1.14')) return 'forge';
  if (!isVersionLessThan(mcVersion, '1.20.1')) return 'neoforge';
  return 'fabric';
}

export const useDownloadStore = defineStore('download', () => {
  // 版本选择
  const mcVersions = ref<MinecraftVersion[]>([]);
  const selectedMcVersion = ref('');
  const loadingMcVersions = ref(false);

  const selectedLoader = ref('');
  const directDownload = computed(() => isServerProject(selectedLoader.value));
  const serverVersions = ref<Partial<Record<ServerProject, Set<string>>>>({});
  const availableLoaders = computed(() => {
    const version = selectedMcVersion.value;
    if (!version) return [];
    return [
      ...getAvailableLoaders(version),
      ...SERVER_PROJECTS.filter(project =>
        project === selectedLoader.value || (serverVersions.value[project]?.has(version) ?? true)
      ),
    ];
  });

  const forgePromos = ref<Record<string, { latest?: string; recommended?: string }>>({});

  const loaderVersions = ref<LoaderVersion[]>([]);
  const selectedLoaderVersion = ref('');
  const loadingLoaderVersions = ref(false);
  const loaderVersionsError = ref('');
  let loaderRequest = 0;

  const autoInstall = ref(true);

  // 安装状态
  const installing = ref(false);
  const installCompleted = ref(false);
  const installPath = ref('');

  const serverInstallProgress = ref<ProgressStatus>({
    status: 'normal', percent: 0, display: false
  });

  const serverInstallInfo = ref<ServerInstallInfo>({
    modpackName: '', minecraftVersion: '', loaderType: '', loaderVersion: '',
    currentStep: '', stepIndex: 0, totalSteps: 0, message: '',
    status: 'idle', error: '', installPath: '', duration: 0
  });

  // 完成时间戳
  const taskCompletedAt = ref<number>(0);

  const canInstall = computed(() =>
    !installing.value && !installCompleted.value && !loadingLoaderVersions.value &&
    !!selectedMcVersion.value && !!selectedLoader.value &&
    loaderVersions.value.some(version => version.version === selectedLoaderVersion.value)
  );

  // Fetch methods — now using Wails bindings instead of HTTP
  async function fetchMcVersions() {
    loadingMcVersions.value = true;
    try {
      const data = await DownloadService.FetchMcVersions();
      if (data?.versions) {
        mcVersions.value = data.versions.filter(
          (v): v is typeof v & MinecraftVersion => v.type === 'release'
        );
      }
    } catch { mcVersions.value = []; }
    finally { loadingMcVersions.value = false; }
  }

  async function fetchForgePromos() {
    try {
      const data = await DownloadService.FetchForgePromos();
      if (data) forgePromos.value = data as any;
    } catch { forgePromos.value = {}; }
  }

  async function fetchServerVersions() {
    await Promise.all(SERVER_PROJECTS.map(async project => {
      try {
        const versions = await DownloadService.FetchServerVersions(project);
        if (versions) serverVersions.value[project] = new Set(versions);
      } catch {
        // Keep the project selectable; the build endpoint can still be used.
      }
    }));
  }

  function handleMcVersionChange() {
    const version = selectedMcVersion.value;
    selectedLoader.value = version ? getDefaultLoader(version, getAvailableLoaders(version)) : '';
    fetchLoaderVersions();
  }

  function sortLoaderVersions(loader: string) {
    const promo = forgePromos.value[selectedMcVersion.value];
    loaderVersions.value.sort((a, b) => {
      if (loader === 'forge' && promo) {
        const aPri = promo.recommended === a.version ? 0 : promo.latest === a.version ? 1 : 2;
        const bPri = promo.recommended === b.version ? 0 : promo.latest === b.version ? 1 : 2;
        if (aPri !== bPri) return aPri - bPri;
      } else if (loader === 'neoforge') {
        if (a.latest && !b.latest) return -1;
        if (!a.latest && b.latest) return 1;
      } else if (loader === 'fabric') {
        if (a.stable && !b.stable) return -1;
        if (!a.stable && b.stable) return 1;
      }
      return b.version.localeCompare(a.version, undefined, { numeric: true });
    });
  }

  async function fetchLoaderVersions() {
    const request = ++loaderRequest;
    const mcVersion = selectedMcVersion.value;
    const loader = selectedLoader.value;
    selectedLoaderVersion.value = '';
    loaderVersions.value = [];
    loaderVersionsError.value = '';
    if (!mcVersion || !loader) {
      loadingLoaderVersions.value = false;
      return;
    }
    loadingLoaderVersions.value = true;
    try {
      let data: LoaderVersion[] | null;
      switch (loader) {
        case 'forge': data = await DownloadService.FetchForgeVersions(mcVersion); break;
        case 'neoforge': data = await DownloadService.FetchNeoForgeVersions(mcVersion); break;
        case 'fabric': data = await DownloadService.FetchFabricVersions(mcVersion); break;
        default:
          if (!isServerProject(loader)) return;
          data = await DownloadService.FetchServerBuilds(loader, mcVersion);
      }
      if (request === loaderRequest && Array.isArray(data)) {
        loaderVersions.value = data;
        if (!isServerProject(loader)) sortLoaderVersions(loader);
      }
    } catch (error) {
      if (request === loaderRequest) loaderVersionsError.value = errorText(error);
    } finally {
      if (request === loaderRequest) loadingLoaderVersions.value = false;
    }
  }

  function getForgeBadge(version: string): string | null {
    const promo = forgePromos.value[selectedMcVersion.value];
    if (!promo) return null;
    if (promo.latest === version) return 'latest';
    if (promo.recommended === version) return 'recommended';
    return null;
  }

  function startInstall() {
    installing.value = true;
    installCompleted.value = false;
    serverInstallProgress.value.display = true;
    serverInstallProgress.value.percent = 0;
    serverInstallProgress.value.status = 'active';
    serverInstallInfo.value.status = 'installing';
    serverInstallInfo.value.error = '';
  }

  function handleServerInstallStart(data: any) {
    installing.value = true;
    installCompleted.value = false;
    serverInstallProgress.value = { status: 'active', percent: 0, display: true };
    serverInstallInfo.value = {
      modpackName: data.modpackName || '',
      minecraftVersion: data.minecraftVersion || '',
      loaderType: data.loaderType || '',
      loaderVersion: data.loaderVersion || '',
      currentStep: '',
      stepIndex: 0,
      totalSteps: 0,
      message: '',
      status: 'installing',
      error: '',
      installPath: '',
      duration: 0
    };
  }

  function handleServerInstallStep(data: any) {
    serverInstallProgress.value.percent = 0;
    serverInstallInfo.value.message = '';
    serverInstallInfo.value.currentStep = data.step || '';
    serverInstallInfo.value.stepIndex = data.stepIndex || 0;
    serverInstallInfo.value.totalSteps = data.totalSteps || 0;
    if (data.message) serverInstallInfo.value.message = data.message;
  }

  function handleServerInstallProgress(data: any) {
    if (data.progress !== undefined) serverInstallProgress.value.percent = data.progress;
    serverInstallInfo.value.message = data.step || '';
  }

  function handleServerInstallComplete(data: any) {
    serverInstallProgress.value.percent = 100;
    serverInstallProgress.value.status = 'success';
    serverInstallInfo.value.status = 'completed';
    serverInstallInfo.value.installPath = data.installPath || '';
    serverInstallInfo.value.duration = data.duration || 0;
    installCompleted.value = true;
    installing.value = false;
    installPath.value = data.installPath || '';
    taskCompletedAt.value = Date.now();
  }

  function handleServerInstallError(error: string) {
    serverInstallProgress.value.status = 'exception';
    serverInstallInfo.value.status = 'error';
    serverInstallInfo.value.error = error;
    installing.value = false;
  }

  function resetState() {
    ++loaderRequest;
    selectedMcVersion.value = '';
    selectedLoader.value = '';
    selectedLoaderVersion.value = '';
    loaderVersions.value = [];
    loaderVersionsError.value = '';
    loadingLoaderVersions.value = false;
    autoInstall.value = true;
    installPath.value = '';
    installing.value = false;
    installCompleted.value = false;
    serverInstallProgress.value = { status: 'normal', percent: 0, display: false };
    serverInstallInfo.value = {
      modpackName: '', minecraftVersion: '', loaderType: '', loaderVersion: '',
      currentStep: '', stepIndex: 0, totalSteps: 0, message: '',
      status: 'idle', error: '', installPath: '', duration: 0
    };
    taskCompletedAt.value = 0;
  }

  // 检查并恢复状态
  function checkAndRestoreState() {
    // 如果安装完成超过 3 分钟，重置状态
    if (taskCompletedAt.value > 0 && Date.now() - taskCompletedAt.value > 180000) {
      resetState();
    }
  }

  return {
    // 状态
    mcVersions, selectedMcVersion, loadingMcVersions,
    availableLoaders, selectedLoader, directDownload,
    loaderVersions, selectedLoaderVersion, loadingLoaderVersions, loaderVersionsError,
    autoInstall, installPath,
    installing, installCompleted,
    serverInstallProgress, serverInstallInfo,
    // 方法
    fetchMcVersions, fetchForgePromos, fetchServerVersions,
    handleMcVersionChange, fetchLoaderVersions,
    getForgeBadge,
    canInstall,
    startInstall,
    handleServerInstallStart,
    handleServerInstallStep,
    handleServerInstallProgress,
    handleServerInstallComplete,
    handleServerInstallError,
    resetState,
    checkAndRestoreState
  };
});
