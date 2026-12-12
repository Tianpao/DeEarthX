<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { message } from 'antdv-next';
import { PlusOutlined, DeleteOutlined, FolderOutlined, ExclamationCircleOutlined, EditOutlined } from '@antdv-next/icons';
import { useI18n } from 'vue-i18n';
import { GetTemplates, CreateTemplate, UpdateTemplate, DeleteTemplate, OpenTemplateFolder } from '&/dex/backend/services/templateservice';

const { t } = useI18n();

interface Template {
    id: string;
    metadata: {
        name: string;
        version: string;
        description: string;
        author: string;
        created: string;
        type: string;
    };
}

const templates = ref<Template[]>([]);
const loading = ref(false);
const showCreateModal = ref(false);
const showDeleteModal = ref(false);
const showEditModal = ref(false);
const deletingTemplate = ref<Template | null>(null);
const editingTemplate = ref<Template | null>(null);

const newTemplate = ref({
    name: '',
    version: '1.0.0',
    description: '',
    author: ''
});

async function loadTemplates() {
    loading.value = true;
    try {
        const result = await GetTemplates();
        if (result) {
            templates.value = result;
        } else {
            message.error(t('home.template_load_failed'));
        }
    } catch (error) {
        console.error('加载模板列表失败:', error);
        message.error(t('home.template_load_failed'));
    } finally {
        loading.value = false;
    }
}

function openCreateModal() {
    newTemplate.value = {
        name: '',
        version: '1.0.0',
        description: '',
        author: ''
    };
    showCreateModal.value = true;
}

async function createTemplate() {
    if (!newTemplate.value.name) {
        message.error(t('template.name_required'));
        return;
    }

    try {
        await CreateTemplate(
            newTemplate.value.name,
            newTemplate.value.version,
            newTemplate.value.description,
            newTemplate.value.author
        );
        message.success(t('template.create_success'));
        showCreateModal.value = false;
        await loadTemplates();
    } catch (error) {
        console.error('创建模板失败:', error);
        message.error(t('template.create_failed'));
    }
}

function openDeleteModal(template: Template) {
    deletingTemplate.value = template;
    showDeleteModal.value = true;
}

async function confirmDelete() {
    if (!deletingTemplate.value) return;

    try {
        await DeleteTemplate(deletingTemplate.value.id);
        message.success(t('template.delete_success'));
        showDeleteModal.value = false;
        await loadTemplates();
    } catch (error) {
        console.error('删除模板失败:', error);
        message.error(t('template.delete_failed'));
    }
}

async function openTemplateFolder(template: Template) {
    try {
        await OpenTemplateFolder(template.id);
    } catch (error) {
        console.error('打开文件夹失败:', error);
        message.error(t('template.open_folder_failed'));
    }
}

function openEditModal(template: Template) {
    editingTemplate.value = template;
    newTemplate.value = {
        name: template.metadata.name,
        version: template.metadata.version,
        description: template.metadata.description,
        author: template.metadata.author
    };
    showEditModal.value = true;
}

async function updateTemplate() {
    if (!editingTemplate.value || !newTemplate.value.name) {
        message.error(t('template.name_required'));
        return;
    }

    try {
        await UpdateTemplate(
            editingTemplate.value.id,
            newTemplate.value.name,
            newTemplate.value.version,
            newTemplate.value.description,
            newTemplate.value.author
        );
        message.success(t('template.update_success'));
        showEditModal.value = false;
        await loadTemplates();
    } catch (error) {
        console.error('更新模板失败:', error);
        message.error(t('template.update_failed'));
    }
}

onMounted(() => {
    loadTemplates();
});
</script>

<template>
    <div class="ui-page">
        <div class="ui-container">
            <header class="ui-page-header template-header">
                <h1>{{ t('template.title') }}</h1>
                <a-button type="primary" @click="openCreateModal" class="template-action-button create-button">
                    <template #icon>
                        <PlusOutlined />
                    </template>
                    <span>{{ t('template.create_button') }}</span>
                </a-button>
            </header>

            <section class="ui-panel templates-panel">
                <a-spin :spinning="loading">
                    <div v-if="templates.length === 0 && !loading" class="template-empty">
                        <div class="empty-icon">
                            <FolderOutlined style="font-size: 26px;" />
                        </div>
                        <h2>{{ t('template.empty') }}</h2>
                        <p>{{ t('template.empty_hint') }}</p>
                    </div>

                    <div v-else class="template-grid">
                        <article
                            v-for="template in templates"
                            :key="template.id"
                            class="template-card"
                        >
                            <div class="tw:flex tw:items-start tw:justify-between tw:gap-3">
                                <div class="tw:min-w-0 tw:flex-1">
                                    <h3 class="template-name">{{ template.metadata.name }}</h3>
                                    <p class="tw:mt-2 tw:line-clamp-3 tw:text-sm tw:leading-6 tw:text-slate-500">{{ template.metadata.description }}</p>
                                </div>
                                <a-tag class="template-version" :bordered="false">{{ template.metadata.version }}</a-tag>
                            </div>

                            <div class="template-meta">
                                <div class="tw:min-w-0">
                                    <div class="tw:text-xs tw:text-slate-400">{{ t('template.author') }}</div>
                                    <div class="tw:truncate tw:text-sm tw:text-slate-700">{{ template.metadata.author || '-' }}</div>
                                </div>
                                <div class="tw:min-w-0">
                                    <div class="tw:text-xs tw:text-slate-400">Created</div>
                                    <div class="tw:truncate tw:text-sm tw:text-slate-700">{{ template.metadata.created }}</div>
                                </div>
                            </div>

                            <div class="template-actions">
                                <a-button size="small" @click="openTemplateFolder(template)" class="template-action-button template-action-button--subtle">
                                    <template #icon>
                                        <FolderOutlined class="ui-mint-icon" />
                                    </template>
                                    <span>{{ t('template.open_folder') }}</span>
                                </a-button>
                                <a-button size="small" @click="openEditModal(template)" class="template-action-button template-action-button--subtle">
                                    <template #icon>
                                        <EditOutlined class="ui-mint-icon" />
                                    </template>
                                    <span>{{ t('template.edit_button') }}</span>
                                </a-button>
                                <a-button size="small" danger @click="openDeleteModal(template)" class="template-action-button template-action-button--danger">
                                    <template #icon>
                                        <DeleteOutlined />
                                    </template>
                                    <span>{{ t('template.delete_button') }}</span>
                                </a-button>
                            </div>
                        </article>
                    </div>
                </a-spin>
            </section>
        </div>

        <a-modal
            v-model:open="showCreateModal"
            :title="t('template.create_title')"
            @ok="createTemplate"
            :ok-text="t('common.confirm')"
            :cancel-text="t('common.cancel')"
        >
            <a-form layout="vertical">
                <a-form-item :label="t('template.name')" required>
                    <a-input v-model:value="newTemplate.name" :placeholder="t('template.name_placeholder')" />
                </a-form-item>
                <a-form-item :label="t('template.version')">
                    <a-input v-model:value="newTemplate.version" :placeholder="t('template.version_placeholder')" />
                </a-form-item>
                <a-form-item :label="t('template.description')">
                    <a-textarea v-model:value="newTemplate.description" :placeholder="t('template.description_placeholder')" :rows="4" />
                </a-form-item>
                <a-form-item :label="t('template.author')">
                    <a-input v-model:value="newTemplate.author" :placeholder="t('template.author_placeholder')" />
                </a-form-item>
            </a-form>
        </a-modal>

        <a-modal
            v-model:open="showDeleteModal"
            :title="t('template.delete_title')"
            @ok="confirmDelete"
            :ok-text="t('common.confirm')"
            :cancel-text="t('common.cancel')"
            ok-type="danger"
        >
            <div class="tw:flex tw:items-start tw:gap-3">
                <ExclamationCircleOutlined style="font-size: 24px; color: #ff4d4f;" />
                <div>
                    <p class="tw:mb-2">{{ t('template.delete_confirm', { name: deletingTemplate?.metadata.name }) }}</p>
                    <p class="tw:text-sm tw:text-gray-500">{{ t('template.delete_warning') }}</p>
                </div>
            </div>
        </a-modal>

        <a-modal
            v-model:open="showEditModal"
            :title="t('template.edit_title')"
            @ok="updateTemplate"
            :ok-text="t('common.confirm')"
            :cancel-text="t('common.cancel')"
        >
            <a-form layout="vertical">
                <a-form-item :label="t('template.name')" required>
                    <a-input v-model:value="newTemplate.name" :placeholder="t('template.name_placeholder')" />
                </a-form-item>
                <a-form-item :label="t('template.version')">
                    <a-input v-model:value="newTemplate.version" :placeholder="t('template.version_placeholder')" />
                </a-form-item>
                <a-form-item :label="t('template.description')">
                    <a-textarea v-model:value="newTemplate.description" :placeholder="t('template.description_placeholder')" :rows="4" />
                </a-form-item>
                <a-form-item :label="t('template.author')">
                    <a-input v-model:value="newTemplate.author" :placeholder="t('template.author_placeholder')" />
                </a-form-item>
            </a-form>
        </a-modal>
    </div>
</template>

<style scoped>
.template-header { display: grid; grid-template-columns: 1fr auto 1fr; align-items: center; gap: 12px; }
.template-header h1 { grid-column: 2; }
.create-button { justify-self: end; }
.templates-panel { container-type: inline-size; }
.template-empty { display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 48px 16px; text-align: center; }
.empty-icon { display: grid; place-items: center; width: 56px; height: 56px; margin-bottom: 20px; border-radius: 14px; background: var(--ant-color-primary-bg); color: var(--ui-icon-mint); }
.template-empty h2 { margin: 0; font-size: 16px; font-weight: 500; }
.template-empty p { max-width: 400px; margin: 8px 0 0; font-size: 13px; line-height: 1.7; color: var(--ant-color-text-secondary); }
.template-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr)); gap: 16px; min-height: 100px; }
.template-card { display: flex; flex-direction: column; min-width: 0; padding: 20px; border: 1px solid var(--ant-color-border-secondary); border-radius: 10px; background: var(--ant-color-bg-container); }
.template-name { margin: 0; font-size: 15px; font-weight: 600; overflow-wrap: anywhere; }
.template-version { margin: 0; max-width: 40%; white-space: normal; overflow-wrap: anywhere; background: var(--ant-color-primary-bg); color: var(--ant-color-primary-text); }
.template-meta { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; margin-top: auto; padding-block: 20px; }
.template-actions { display: flex; flex-wrap: wrap; gap: 8px; padding-top: 16px; border-top: 1px solid var(--ant-color-border-secondary); }
@media (max-width: 720px) {
    .template-header { display: flex; flex-direction: column; }
}
@media (max-width: 600px) {
    .template-empty { padding: 32px 8px; }
}
.template-action-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.45rem;
    min-height: 34px;
    font-weight: 500;
}

.template-action-button :deep(.ant-btn-icon) {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    line-height: 1;
}

.template-action-button :deep(.ant-btn-icon .anticon) {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    line-height: 1;
    vertical-align: middle;
}

.template-action-button span {
    display: inline-flex;
    align-items: center;
    line-height: 1.1;
}

.template-action-button--subtle {
    border-color: var(--ant-color-border);
    background: var(--ant-color-bg-container);
    color: var(--ant-color-text);
}

.template-action-button--subtle:hover {
    border-color: var(--ant-color-primary);
    color: var(--ant-color-primary-text);
}

.template-action-button--danger {
    font-weight: 600;
}
</style>
