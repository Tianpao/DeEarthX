<script lang="ts" setup>
import { inject, watch, computed } from 'vue';
import { message } from 'ant-design-vue';
import { useI18n } from 'vue-i18n';
import { useTaskProcessor } from '@/composables/useTaskProcessor';
import { useProgressStore } from '@/stores/progress';
import FileSelector from '@/components/FileSelector.vue';

const { t } = useI18n();
const store = useProgressStore();
const droppedFilePaths = inject<ReturnType<typeof import('@/composables/useDragDrop').useDragDrop>['droppedFilePaths']>('droppedFilePaths');
const clearDroppedFile = inject<(() => void) | undefined>('clearDroppedFile');
const { handleStartProcess } = useTaskProcessor();
const filePaths = computed({
    get: () => store.droppedFilePath ? [store.droppedFilePath] : [],
    set: (value: string[]) => {
        if (value.length > 0) { store.setDroppedFilePath(value[0]); store.uploadDisabled = true; }
        else handleFileRemove();
    }
});
function handleFileRemove() { if (store.isProcessing) return; store.clearDroppedFilePath(); store.uploadDisabled = false; }
watch(() => droppedFilePaths?.value ?? [], paths => {
    if (!paths.length) return;
    if (store.isProcessing) { clearDroppedFile?.(); return; }
    if (paths.length > 1) message.warning(t('home.only_one_file'));
    else if (!['.zip', '.mrpack'].includes(paths[0].toLowerCase().slice(paths[0].lastIndexOf('.')))) message.warning(t('home.only_zip_mrpack'));
    else { store.setDroppedFilePath(paths[0]); store.uploadDisabled = true; }
    clearDroppedFile?.();
});
</script>

<template>
    <div class="tw:h-full tw:w-full tw:flex tw:flex-col tw:justify-center tw:items-center tw:p-4">
        <div class="tw:w-full tw:max-w-2xl tw:flex tw:flex-col tw:items-center">
            <div>
                <h1 class="tw:text-4xl tw:text-center tw:animate-pulse">{{ t('common.app_name') }}</h1>
                <h1 class="tw:text-sm tw:text-gray-500 tw:text-center">{{ t('home.title') }}</h1>
            </div>
            <div class="tw:w-full tw:max-w-md">
                <FileSelector :accept="['zip', 'mrpack']" :multiple="false" :disabled="store.uploadDisabled"
                    v-model:files="filePaths" @remove="handleFileRemove" :title="t('home.upload_title')" :hint="t('home.upload_hint')" />
            </div>
            <div class="tw:flex tw:items-center tw:gap-2 tw:mt-8">
                <a-popover :trigger="['hover', 'click']" :content="store.javaChecking ? '正在检测本机 Java 环境' : '未检测到本机java环境 请安装java'" :open="store.javaAvailable ? false : undefined">
                    <span>
                        <a-select :options="store.modeOptions" :value="store.selectedMode" :disabled="store.isProcessing"
                            style="width: 120px" @select="store.handleModeSelect"
                            @dropdown-visible-change="(open: boolean) => { if (open) store.checkJava(); }" />
                    </span>
                </a-popover>
                <a-button v-if="store.selectedMode === 'server'" :disabled="store.isProcessing" @click="store.openTemplateModal">{{ t('home.template_select_button') }}</a-button>
            </div>
            <div v-if="store.selectedMode === 'server'" class="tw:text-xs tw:text-gray-500 tw:mt-2">{{ t('home.template_selected') }}: {{ store.currentTemplateName }}</div>
            <a-button :disabled="store.startButtonDisabled || (store.selectedMode === 'server' && (!store.javaAvailable || store.javaChecking))"
                type="primary" @click="handleStartProcess" style="margin-top: 6px">{{ t('common.start') }}</a-button>
        </div>
        <a-modal v-model:open="store.showTemplateModal" :title="t('home.template_select_title')" :footer="null" width="700px">
            <a-spin :spinning="store.loadingTemplates">
                <p class="tw:mb-4 tw:text-gray-600">{{ t('home.template_select_desc') }}</p>
                <div class="tw:max-h-96 tw:overflow-y-auto tw:pr-2">
                    <div class="tw:grid tw:grid-cols-2 tw:gap-3">
                        <div @click="store.selectTemplate('0')" class="template-option" :class="{ selected: store.selectedTemplate === '0' }">
                            <h3>{{ t('home.template_official_loader') }}</h3><p>{{ t('home.template_official_loader_desc') }}</p>
                        </div>
                        <div v-for="template in store.templates" :key="template.id" @click="store.selectTemplate(template.id)"
                            class="template-option" :class="{ selected: store.selectedTemplate === template.id }">
                            <h3 class="tw:truncate">{{ template.metadata.name }}</h3>
                            <p class="tw:line-clamp-2">{{ template.metadata.description }}</p>
                            <div class="tw:flex tw:justify-between tw:text-xs tw:text-gray-500 tw:mt-2"><span>{{ template.metadata.author }}</span><a-tag color="blue">{{ template.metadata.version }}</a-tag></div>
                        </div>
                    </div>
                    <div v-if="!store.templates.length && !store.loadingTemplates" class="tw:text-center tw:py-8 tw:text-gray-500">{{ t('home.template_load_failed') }}</div>
                </div>
            </a-spin>
        </a-modal>
    </div>
</template>

<style scoped>
.template-option { padding: 12px; border: 2px solid #e5e7eb; border-radius: 8px; cursor: pointer; transition: border-color .2s, background .2s; }
.template-option.selected { border-color: #3b82f6; background: #eff6ff; }
.template-option h3 { font-size: 16px; font-weight: 600; margin-bottom: 4px; }.template-option p { font-size: 12px; color: #6b7280; }
</style>
