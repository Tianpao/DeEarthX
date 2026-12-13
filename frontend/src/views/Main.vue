<script lang="ts" setup>
import { inject, watch, computed, ref } from 'vue';
import { Dialogs } from '@wailsio/runtime';
import { DownOutlined, FileZipOutlined, FolderOutlined, InboxOutlined } from '@antdv-next/icons';
import { message } from 'antdv-next';
import { useI18n } from 'vue-i18n';
import { useTaskProcessor } from '@/composables/useTaskProcessor';
import { useProgressStore } from '@/stores/progress';
import TemplateCard from '@/components/TemplateCard.vue';
import { PreviewModpack } from '&/dex/backend/services/modpackservice';
import type { ModpackPreview } from '&/dex/backend/services/models';
import curseforge from '@/assets/platforms/curseforge.svg';
import modrinth from '@/assets/platforms/modrinth.svg';
import mcbbs from '@/assets/platforms/mcbbs.svg';
import multimc from '@/assets/platforms/multimc.svg';
import { formatFileSize } from '@/utils/format';
import { notifyError } from '@/composables/useErrorHandler';

const { t } = useI18n();
const store = useProgressStore();
const droppedFilePaths = inject<ReturnType<typeof import('@/composables/useDragDrop').useDragDrop>['droppedFilePaths']>('droppedFilePaths');
const clearDroppedFile = inject<(() => void) | undefined>('clearDroppedFile');
const { handleStartProcess } = useTaskProcessor();
const fileName = computed(() => store.droppedFilePath?.replace(/[/\\]+$/, '').split(/[/\\]/).pop());
const platforms: Record<string, { name: string; icon: string }> = {
    curseforge: { name: 'CurseForge', icon: curseforge },
    modrinth: { name: 'Modrinth', icon: modrinth },
    mcbbs: { name: 'MCBBS', icon: mcbbs },
    multimc: { name: 'MMC Pack', icon: multimc }
};
const platform = ref<{ name: string; icon: string }>();
const platformMask = computed(() => platform.value && `url("${platform.value.icon}")`);
const fileSize = ref('');
const directory = ref<ModpackPreview>();
watch(() => store.droppedFilePath, async (path, _, onCleanup) => {
    platform.value = undefined;
    fileSize.value = '';
    directory.value = undefined;
    if (!path) return;
    let stale = false;
    onCleanup(() => { stale = true; });
    const preview = await PreviewModpack(path).catch(() => null);
    if (stale || !preview) return;
    if (preview.directory && !preview.error) directory.value = preview;
    platform.value = platforms[preview.platform];
    if (preview.size >= 0) fileSize.value = formatFileSize(preview.size);
}, { immediate: true });

let selection = 0;
async function selectFile(paths: string[]) {
    if (!paths[0] || store.isProcessing) return;
    if (paths.length > 1) {
        message.warning(t('home.only_one_file'));
        return;
    }
    const current = ++selection;
    try {
        const preview = await PreviewModpack(paths[0]);
        if (current !== selection || store.isProcessing) return;
        if (preview.error) {
            message.warning(preview.error);
            return;
        }
        store.setDroppedFilePath(paths[0]);
    } catch (error) {
        if (current === selection) notifyError(t('home.select_failed'), error);
    }
}
async function browse() {
    if (store.isProcessing) return;
    try {
        const path = await Dialogs.OpenFile({
            CanChooseFiles: true,
            CanChooseDirectories: false,
            AllowsMultipleSelection: false,
            Filters: [{ DisplayName: '.zip, .mrpack', Pattern: '*.zip;*.mrpack' }]
        });
        if (path) await selectFile([path]);
    } catch (error) {
        notifyError(t('home.select_failed'), error);
    }
}
watch(() => droppedFilePaths?.value ?? [], paths => {
    if (!paths.length) return;
    selectFile(paths);
    clearDroppedFile?.();
});
</script>

<template>
    <div class="home tw:flex tw:flex-col tw:items-center tw:overflow-y-auto tw:p-4">
        <div class="tw:w-full tw:max-w-[520px] tw:my-auto tw:flex tw:flex-col tw:items-center">
            <header class="tw:text-center">
                <h1>{{ t('common.app_name') }}</h1>
                <p>{{ t('home.title') }}</p>
            </header>
            <button v-if="!fileName" class="drop-zone" data-file-drop-target :disabled="store.isProcessing" @click="browse()">
                <InboxOutlined class="file-icon" />
                <span class="prompt">{{ t('home.upload_title') }}</span>
                <span class="release">{{ t('home.release') }}</span>
                <span class="formats format-list">
                    <span><b>.zip</b> {{ t('home.zip_platforms') }}</span>
                    <span><b>.mrpack</b> Modrinth</span>
                    <span><FolderOutlined /> {{ t('home.version_folder') }}</span>
                </span>
            </button>
            <div v-else class="drop-zone file-card" data-file-drop-target>
                <FolderOutlined v-if="directory" class="file-icon" />
                <span v-else-if="platform" class="platform-icon" aria-hidden="true" :style="{ maskImage: platformMask }"></span>
                <FileZipOutlined v-else class="file-icon" />
                <div class="file-info" :title="store.droppedFilePath ?? undefined">
                    <div class="tw:truncate">{{ directory?.name ?? fileName }}</div>
                    <span v-if="directory" class="formats file-meta">
                        <span>Minecraft {{ directory.minecraft }}</span>
                        <span>{{ directory.loader }} {{ directory.loaderVersion }}</span>
                    </span>
                    <span v-else class="formats file-meta">
                        <span v-if="platform">{{ platform.name }}</span>
                        <span>{{ fileName.split('.').pop()?.toUpperCase() }}</span>
                        <span v-if="fileSize">{{ fileSize }}</span>
                    </span>
                </div>
                <span class="release">{{ t('home.release') }}</span>
                <div class="file-actions">
                    <a-button size="small" :disabled="store.isProcessing" @click="browse()">{{ directory ? t('home.select_archive') : t('home.replace') }}</a-button>
                    <a-button size="small" type="text" :disabled="store.isProcessing" @click="store.clearDroppedFilePath">{{ t('home.remove') }}</a-button>
                </div>
            </div>
            <div class="choices">
                <div>
                    <div class="field-label">{{ t('home.mode_title') }}</div>
                    <a-popover :trigger="['hover', 'click']" :content="store.javaChecking ? '正在检测本机 Java 环境' : '未检测到本机java环境 请安装java'" :open="store.javaAvailable ? false : undefined">
                        <span class="tw:block">
                            <a-select :options="store.modeOptions" :value="store.selectedMode" :disabled="store.isProcessing"
                                class="tw:w-full" :aria-label="t('home.mode_title')" @select="store.handleModeSelect"
                                @dropdown-visible-change="(open: boolean) => { if (open) store.checkJava(); }" />
                        </span>
                    </a-popover>
                </div>
                <div v-if="store.selectedMode === 'server'">
                    <div class="field-label">{{ t('home.template_select_button') }}</div>
                    <a-button class="template-select" :disabled="store.isProcessing" @click="store.openTemplateModal" :title="store.currentTemplateName">
                        <span class="tw:truncate">{{ store.currentTemplateName }}</span><DownOutlined />
                    </a-button>
                </div>
            </div>
            <a-button :disabled="store.startButtonDisabled || (store.selectedMode === 'server' && (!store.javaAvailable || store.javaChecking))"
                type="primary" @click="handleStartProcess" class="tw:mt-4">{{ t('common.start') }}</a-button>
        </div>
        <a-modal v-model:open="store.showTemplateModal" :title="t('home.template_select_title')" :footer="null" width="700px" centered>
            <a-spin :spinning="store.loadingTemplates">
                <p class="tw:mb-4 tw:text-gray-600">{{ t('home.template_select_desc') }}</p>
                <div class="template-options">
                    <TemplateCard :selected="store.selectedTemplate === '0'" @click="store.selectTemplate('0')" />
                    <TemplateCard v-for="item in store.templates" :key="item.id" :metadata="item.metadata"
                        :selected="store.selectedTemplate === item.id" @click="store.selectTemplate(item.id)" />
                </div>
            </a-spin>
        </a-modal>
    </div>
</template>

<style scoped>
.home { --spacing: clamp(12px, 3vh, 24px); container-type: inline-size; }
header { margin-bottom: var(--spacing); }
header h1 { margin: 0; font-weight: 600; font-size: 36px; line-height: 1.2; letter-spacing: -1px; }
header p { margin: 6px 0 0; color: #63716a; }
.drop-zone {
    display: flex; align-items: center; justify-content: center; gap: 8px; width: 100%;
    background: white; border: 2px dashed var(--ant-color-border); border-radius: 12px;
    padding: 16px; font-size: 16px; transition: border-color .15s, background .15s;
}
button.drop-zone { flex-direction: column; min-height: clamp(150px, 29vh, 190px); cursor: pointer; }
button.drop-zone:hover, .file-drop-target-active { border-color: var(--ant-color-primary); }
.file-icon { color: var(--ant-color-primary); font-size: 38px; }
.formats { font-size: 13px; color: #63716a; }
.format-list, .file-meta { display: flex; flex-wrap: wrap; gap: 2px 16px; }
.format-list { justify-content: center; }
.format-list b { color: var(--ant-color-primary-text); font-weight: 600; }
.platform-icon {
    flex: none; width: 38px; height: 38px;
    background-color: var(--ant-color-primary);
    mask: center / contain no-repeat;
}
.file-meta { column-gap: 0; }
.file-meta span + span::before { content: '·'; margin-inline: 6px; }
.file-card { flex-wrap: wrap; border-style: solid; border-width: 1px; gap: 12px; font-size: 15px; }
.file-info { min-width: 0; flex: 1 1 130px; }
.file-actions { display: flex; gap: 6px; margin-left: auto; }
.release, .file-drop-target-active :is(.prompt,.file-info,.file-actions) { display: none; }
.file-drop-target-active { background: var(--ant-color-primary-bg); }
.file-drop-target-active .release { display: block; color: var(--ant-color-primary-text); }
.choices { display: grid; width: 100%; gap: 12px 16px; grid-template-columns: repeat(2, minmax(0, 1fr)); margin-top: var(--spacing); }
.choices > :only-child { grid-column: 1 / -1; }
.field-label { font-weight: 500; margin-bottom: 6px; }
.template-select { width: 100%; justify-content: space-between; padding-inline: 12px; }
.template-select .anticon { color: var(--ant-color-text-quaternary); font-size: 12px; }
.template-options { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr)); gap: 12px; max-height: min(384px, 52vh); overflow-y: auto; padding: 2px; }
@container (max-width: 460px) { .choices { grid-template-columns: minmax(0, 1fr); } }
@media (max-height: 520px) { header h1 { font-size: 30px; } .home { padding-block: 10px; } }
</style>
