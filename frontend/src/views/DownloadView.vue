<script lang="ts" setup>
import { CloudDownloadOutlined, FolderOpenOutlined } from '@antdv-next/icons';
import { useI18n } from 'vue-i18n';
import { useDownload } from '@/composables/useDownload';
import ErrorDetails from '@/components/ErrorDetails.vue';

const { t } = useI18n();

const {
  mcVersions, selectedMcVersion, loadingMcVersions,
  availableLoaders, selectedLoader, directDownload,
  loaderVersions, selectedLoaderVersion, loadingLoaderVersions, loaderVersionsError,
  autoInstall, installPath,
  installing, installCompleted,
  serverInstallProgress, serverInstallInfo,
  handleMcVersionChange, fetchLoaderVersions, canInstall,
  getForgeBadge,
  startInstall, openInstallFolder, resetState
} = useDownload();

const loaderLabels: Record<string, string> = {
  forge: t('download.loader_forge'),
  neoforge: t('download.loader_neoforge'),
  fabric: t('download.loader_fabric'),
  paper: 'Paper',
  purpur: 'Purpur',
  folia: 'Folia',
};
</script>

<template>
  <div class="ui-page">
    <div class="ui-container">
      <header class="ui-page-header">
        <h1>{{ t('download.title') }}</h1>
      </header>

      <section class="ui-panel download-panel">
        <div class="download-form">
          <div class="form-section form-section-full">
            <div class="tw:mb-3">
              <div class="tw:text-sm tw:font-medium tw:text-slate-800">{{ t('download.step1_title') }}</div>
              <div class="tw:mt-1 tw:text-xs tw:text-slate-500">{{ t('download.step1_desc') }}</div>
            </div>
            <a-select
              v-model:value="selectedMcVersion"
               :loading="loadingMcVersions"
               :disabled="installing || installCompleted"
              :placeholder="t('download.select_mc_version')"
              :aria-label="t('download.step1_title')"
              class="tw:w-full"
              @change="handleMcVersionChange"
              show-search
              :filter-option="(input: string, option: any) => option.value.toLowerCase().includes(input.toLowerCase())"
            >
              <a-select-option v-for="v in mcVersions" :key="v.id" :value="v.id">
                {{ v.id }}
              </a-select-option>
            </a-select>
          </div>

          <div v-if="selectedMcVersion && availableLoaders.length > 0" class="form-section form-section-full">
            <div class="tw:mb-3">
              <div class="tw:text-sm tw:font-medium tw:text-slate-800">{{ t('download.step2_title') }}</div>
              <div class="tw:mt-1 tw:text-xs tw:text-slate-500">{{ t('download.step2_desc') }}</div>
            </div>
            <a-radio-group
              v-model:value="selectedLoader"
              :disabled="installing || installCompleted"
              :aria-label="t('download.step2_title')"
              :options="availableLoaders.map(value => ({ value, label: loaderLabels[value] ?? value }))"
              class="loader-options"
              @change="fetchLoaderVersions"
            />
          </div>

          <div v-if="selectedLoader" class="form-section form-section-full">
            <div class="tw:mb-3">
              <div class="tw:text-sm tw:font-medium tw:text-slate-800">{{ t(directDownload ? 'download.build_version' : 'download.step3_title') }}</div>
              <div class="tw:mt-1 tw:text-xs tw:text-slate-500">{{ t(directDownload ? 'download.build_version_desc' : 'download.step3_desc') }}</div>
            </div>
            <a-select
              v-model:value="selectedLoaderVersion"
              :loading="loadingLoaderVersions"
              :disabled="installing || installCompleted || loadingLoaderVersions"
              :placeholder="t(directDownload ? 'download.select_build_version' : 'download.select_loader_version')"
              :aria-label="t(directDownload ? 'download.build_version' : 'download.step3_title')"
              class="tw:w-full"
              show-search
              :filter-option="(input: string, option: any) => option.value.toLowerCase().includes(input.toLowerCase())"
            >
              <a-select-option v-for="v in loaderVersions" :key="v.version" :value="v.version">
                <div class="tw:flex tw:items-center tw:gap-2">
                  <span>{{ v.version }}</span>
                  <a-tag v-if="selectedLoader === 'forge' && getForgeBadge(v.version)" color="blue" class="tw:text-[10px] tw:leading-none">
                    {{ t(`download.${getForgeBadge(v.version)}`) }}
                  </a-tag>
                  <a-tag v-if="(directDownload || selectedLoader === 'neoforge') && v.latest" color="green" class="tw:text-[10px] tw:leading-none">
                    {{ t('download.latest') }}
                  </a-tag>
                  <a-tag v-if="selectedLoader === 'fabric' && v.stable" color="green" class="tw:text-[10px] tw:leading-none">
                    stable
                  </a-tag>
                  <a-tag v-if="directDownload && v.channel && v.channel !== 'STABLE'" color="orange" class="tw:text-[10px] tw:leading-none">
                    {{ v.channel }}
                  </a-tag>
                </div>
              </a-select-option>
            </a-select>
            <div v-if="loaderVersionsError" class="tw:mt-2">
              <ErrorDetails :title="t('download.version_fetch_failed')" :description="loaderVersionsError" />
              <a-button size="small" class="tw:mt-2" @click="fetchLoaderVersions">{{ t('download.fetch_versions') }}</a-button>
            </div>
            <p v-else-if="!loadingLoaderVersions && !loaderVersions.length" class="tw:mt-2 tw:text-xs tw:text-slate-500">
              {{ t(directDownload ? 'download.no_build_versions' : 'download.no_loader_versions') }}
            </p>
          </div>

          <div v-if="selectedLoaderVersion" class="form-section form-section-full install-section">
            <div v-if="!directDownload" class="tw:mb-4">
              <div class="tw:text-sm tw:font-medium tw:text-slate-800">{{ t('download.step4_title') }}</div>
              <div class="tw:mt-1 tw:text-xs tw:text-slate-500">{{ t('download.step4_desc') }}</div>
            </div>

            <a-radio-group v-if="!directDownload" v-model:value="autoInstall" :disabled="installing || installCompleted" class="install-options" :aria-label="t('download.step4_title')">
              <label class="install-option" :class="{ 'is-selected': autoInstall }">
                <a-radio :value="true" />
                <div>
                  <div class="tw:text-sm tw:font-medium tw:text-slate-800">{{ t('download.option_auto_install') }}</div>
                  <p class="tw:mt-1 tw:text-xs tw:leading-5 tw:text-slate-500">{{ t('download.option_auto_install_desc') }}</p>
                </div>
              </label>
              <label class="install-option" :class="{ 'is-selected': !autoInstall }">
                <a-radio :value="false" />
                <div>
                  <div class="tw:text-sm tw:font-medium tw:text-slate-800">{{ t('download.option_manual_script') }}</div>
                  <p class="tw:mt-1 tw:text-xs tw:leading-5 tw:text-slate-500">
                    {{ t('download.option_manual_script_desc') }}
                    <template v-if="selectedLoader === 'forge' || selectedLoader === 'neoforge'">
                      (install_forge.sh/bat, install_china.sh/bat<span v-if="selectedMcVersion < '1.16.5'">, run.sh</span>)
                    </template>
                    <template v-else>
                      (install.sh/bat, run.sh/bat)
                    </template>
                  </p>
                </div>
              </label>
            </a-radio-group>

            <div v-if="!installing && !installCompleted" class="download-actions">
              <a-button
                type="primary"
                size="large"
                :disabled="!canInstall"
                @click="startInstall"
              >
                <template #icon><CloudDownloadOutlined /></template>
                {{ t(directDownload ? 'download.start_download' : 'download.start_install') }}
              </a-button>
            </div>
          </div>

          <div v-if="installCompleted" class="form-section form-section-full completion-section">
            <a-alert type="success" show-icon>
              <template #title>
                {{ t(directDownload ? 'download.download_completed' : 'download.install_completed') }}
                <span v-if="serverInstallInfo.duration" class="tw:ml-2 tw:text-xs">
                  ({{ t('download.install_duration') }}: {{ (serverInstallInfo.duration / 1000).toFixed(2) }}s)
                </span>
              </template>
              <template #action>
                <div class="tw:flex tw:flex-wrap tw:justify-end tw:gap-2">
                  <a-button v-if="installPath" size="small" @click="openInstallFolder">
                    <template #icon><FolderOpenOutlined /></template>
                    {{ t('download.open_folder') }}
                  </a-button>
                  <a-button size="small" @click="resetState">{{ t('download.reset') }}</a-button>
                </div>
              </template>
            </a-alert>
            <div v-if="installPath" class="tw:mt-3 tw:break-all tw:text-xs tw:text-slate-500">
              {{ installPath }}
            </div>
          </div>

          <div v-if="serverInstallProgress.display && !installCompleted" class="form-section form-section-full progress-section">
            <div class="tw:mb-3 tw:text-sm tw:font-medium tw:text-slate-800">{{ t('home.download_progress') }}</div>
            <a-progress :percent="serverInstallProgress.percent" :status="serverInstallProgress.status" />
            <div v-if="serverInstallInfo.currentStep" class="tw:mt-2 tw:text-xs tw:text-slate-500">
              {{ serverInstallInfo.currentStep }}
              <span v-if="serverInstallInfo.totalSteps > 0">
                ({{ serverInstallInfo.stepIndex }}/{{ serverInstallInfo.totalSteps }})
              </span>
            </div>
            <div v-if="serverInstallInfo.message" class="tw:mt-1 tw:text-xs tw:text-slate-600">
              {{ serverInstallInfo.message }}
            </div>
            <ErrorDetails v-if="serverInstallInfo.status === 'error'" class="tw:mt-2 tw:text-red-600"
              :title="t(directDownload ? 'download.download_failed' : 'download.install_failed')" :description="serverInstallInfo.error" />
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.download-panel { container-type: inline-size; }
.download-form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
}
.form-section { min-width: 0; }
.form-section-full { grid-column: 1 / -1; }
.form-section :deep(.ant-select) { min-width: 0; }
.loader-options { display: flex; flex-wrap: wrap; gap: 8px 16px; width: 100%; }
.install-section, .progress-section {
  border-top: 1px solid var(--ant-color-border-secondary);
  padding-top: 24px;
}
.install-options { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; width: 100%; }
.install-option {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 16px;
  border: 1px solid var(--ant-color-border-secondary);
  border-radius: 10px;
  cursor: pointer;
  overflow-wrap: anywhere;
  transition: background-color .2s, border-color .2s;
}
.install-option > div { min-width: 0; }
.install-option.is-selected { background: var(--ant-color-primary-bg); border-color: var(--ant-color-primary-border); }
.download-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 12px; margin-top: 24px; }
.completion-section { background: var(--ant-color-primary-bg); border-radius: 10px; padding: 16px; }
@container (max-width: 640px) {
    .download-form, .install-options { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 600px) {
  .download-actions > :deep(.ant-btn) { width: 100%; }
}
</style>
