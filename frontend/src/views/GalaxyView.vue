<template>
    <div class="ui-page">
        <div class="ui-container">
            <header class="ui-page-header">
                <h1 class="tw:text-slate-900">{{ t('galaxy.title') }}</h1>
            </header>

            <section class="ui-panel submission-panel">
                <div class="submission-form">
                    <div>
                        <span class="field-label" id="mod-type">{{ t('galaxy.mod_type_label') }}</span>
                        <a-radio-group v-model:value="modType" button-style="solid" aria-labelledby="mod-type" class="mod-types">
                            <a-radio-button value="client">{{ t('galaxy.mod_type_client') }}</a-radio-button>
                            <a-radio-button value="server">{{ t('galaxy.mod_type_server') }}</a-radio-button>
                        </a-radio-group>
                    </div>

                    <div>
                        <div class="field-label">
                            <label for="mod-ids">{{ t('galaxy.modid_label') }}</label>
                            <span class="mod-count tw:text-slate-400">{{ t('galaxy.modid_count', { count: modidList.length }) }}</span>
                        </div>
                        <a-input
                            id="mod-ids"
                            v-model:value="modidInput"
                            :placeholder="t('galaxy.modid_placeholder')"
                            allow-clear
                        />
                    </div>

                    <div class="upload-field">
                        <span class="field-label">{{ t('galaxy.upload_file_label') }}</span>
                        <FileSelector
                            :accept="['jar']"
                            :multiple="true"
                            v-model:files="droppedFiles"
                            @remove="handleRemoveFile"
                            :title="t('galaxy.upload_file_hint')"
                            :hint="t('galaxy.upload_file_support')"
                        />

                        <a-progress v-if="droppedFiles.length && uploading" :percent="uploadProgress" :status="uploadProgress === 100 ? 'success' : 'active'" />
                    </div>

                    <div v-if="droppedFiles.length || modidList.length" class="form-actions">
                        <a-button v-if="droppedFiles.length" type="primary"
                            :loading="uploading" @click="handleUpload">
                            <template #icon><UploadOutlined /></template>
                            {{ uploading ? t('galaxy.uploading') : t('galaxy.start_upload') }}
                        </a-button>
                        <a-button v-if="modidList.length" type="primary" :disabled="uploading" :loading="submitting" @click="confirmOpen = true">
                            <template #icon>
                                <SendOutlined />
                            </template>
                            {{ submitting ? t('galaxy.submitting') : t('galaxy.submit', { type: modType === 'client' ? t('galaxy.mod_type_client') : t('galaxy.mod_type_server') }) }}
                        </a-button>
                    </div>
                </div>
            </section>
        </div>
        <a-modal
            :open="confirmOpen"
            :title="t('galaxy.submit_confirm_title')"
            :cancel-text="t('common.cancel')"
            :ok-text="countdown ? t('galaxy.submit_confirm_countdown', { seconds: countdown }) : t('common.confirm')"
            :ok-button-props="{ disabled: countdown > 0 }"
            :cancel-button-props="{ disabled: submitting }"
            :confirm-loading="submitting"
            :closable="!submitting"
            centered
            @cancel="!submitting && (confirmOpen = false)"
            @ok="handleSubmit"
        >
            <p class="confirm-message">{{ t('galaxy.submit_confirm_content') }}</p>
        </a-modal>
    </div>
</template>

<script lang="ts" setup>
import { ref, computed, inject, watch } from 'vue';
import { UploadOutlined, SendOutlined } from '@antdv-next/icons';
import { message } from 'antdv-next';
import { useI18n } from 'vue-i18n';
import { notifyError } from '@/composables/useErrorHandler';
import { ExtractModIDs, SubmitModIDs } from '&/dex/backend/services/galaxy';
import FileSelector from '@/components/FileSelector.vue';

const { t } = useI18n();
const droppedFilePaths = inject<ReturnType<typeof import('@/composables/useDragDrop').useDragDrop>['droppedFilePaths']>('droppedFilePaths');
const clearDroppedFile = inject<(() => void) | undefined>('clearDroppedFile');

const modType = ref<'client' | 'server'>('client');
const modidList = ref<string[]>([]);
const uploading = ref(false);
const submitting = ref(false);
const confirmOpen = ref(false);
const countdown = ref(0);
const uploadProgress = ref(0);

watch(confirmOpen, (open, _, onCleanup) => {
    if (!open) return;
    countdown.value = 3;
    const timer = window.setInterval(() => {
        if (--countdown.value === 0) window.clearInterval(timer);
    }, 1000);
    onCleanup(() => window.clearInterval(timer));
});

// 文件路径列表
const droppedFiles = ref<string[]>([]);

const modidInput = computed({
    get: () => modidList.value.join(','),
    set: (value: string) => {
        modidList.value = value
            .split(',')
            .map(id => id.trim())
            .filter(id => id.length > 0);
    }
});

function handleRemoveFile(index: number) {
    droppedFiles.value = droppedFiles.value.filter((_, i) => i !== index);
}

// 监听拖放
watch(() => droppedFilePaths && 'value' in droppedFilePaths ? droppedFilePaths.value : [], (paths) => {
    if (paths.length > 0) {
        const validExtensions = ['.jar'];
        const validFiles = paths.filter(p => {
            const ext = p.toLowerCase().substring(p.lastIndexOf('.'));
            return validExtensions.includes(ext);
        });
        if (validFiles.length === 0) {
            message.warning(t('galaxy.only_jar'));
            if (clearDroppedFile) {
                clearDroppedFile();
            }
        } else {
            droppedFiles.value = [...droppedFiles.value, ...validFiles];
            if (clearDroppedFile) {
                clearDroppedFile();
            }
        }
    }
});

const handleUpload = async () => {
    if (droppedFiles.value.length === 0) {
        message.warning(t('galaxy.please_select_file'));
        return;
    }

    uploading.value = true;
    uploadProgress.value = 0;

    try {
        const modids = await ExtractModIDs(droppedFiles.value);

        if (modids && Array.isArray(modids)) {
            let addedCount = 0;
            modids.forEach((modid: string) => {
                if (modid && !modidList.value.includes(modid)) {
                    modidList.value.push(modid);
                    addedCount++;
                }
            });
            message.success(t('galaxy.upload_success', { count: addedCount }));
        } else {
            message.error(t('galaxy.data_format_error'));
        }
    } catch (error) {
        console.error('上传失败:', error);
        notifyError(t('galaxy.upload_error'), error);
    } finally {
        uploading.value = false;
        droppedFiles.value = [];
        uploadProgress.value = 0;
    }
};

const handleSubmit = async () => {
    if (!confirmOpen.value || countdown.value > 0 || submitting.value || !modidList.value.length) return;
    const modTypeText = modType.value === 'client' ? t('galaxy.mod_type_client') : t('galaxy.mod_type_server');
    submitting.value = true;
    try {
        await SubmitModIDs(modType.value, modidList.value);
        message.success(t('galaxy.submit_success', { type: modTypeText }));
        modidList.value = [];
    } catch (error) {
        notifyError(t('galaxy.submit_error'), error);
    } finally {
        submitting.value = false;
        confirmOpen.value = false;
    }
};
</script>

<style scoped>
.confirm-message { margin: 12px 0 20px; line-height: 1.8; }
.submission-panel { container-type: inline-size; }
.mod-count { font-size: 13px; font-weight: 400; }
.submission-form {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    gap: 24px;
}
.submission-form > div { min-width: 0; }
.field-label {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 4px 12px;
    margin-bottom: 10px;
    font-weight: 500;
}
.mod-types { display: flex; }
.mod-types :deep(.ant-radio-button-wrapper) { flex: 1 0 auto; padding-inline: 14px; text-align: center; }
.upload-field, .form-actions { grid-column: 1 / -1; }
.form-actions { display: flex; justify-content: flex-end; gap: 12px; flex-wrap: wrap; }
@container (max-width: 640px) {
    .submission-form { grid-template-columns: minmax(0, 1fr); gap: 20px; }
    .mod-types :deep(.ant-radio-button-wrapper) { padding-inline: 6px; }
}
</style>
