<script lang="ts" setup>
import { onMounted } from 'vue';
import { message } from 'antdv-next';
import { FileSearchOutlined, FolderOpenOutlined } from '@antdv-next/icons';
import { Dialogs } from '@wailsio/runtime';
import { CheckMods } from '&/dex/backend/services/modcheckservice';
import { useI18n } from 'vue-i18n';
import { storeToRefs } from 'pinia';
import { useDeearthStore, type ModCheckResult } from '@/stores/deearth';
import MixinEvidence from '@/components/MixinEvidence.vue';
import { notifyError } from '@/composables/useErrorHandler';

const { t } = useI18n();
const store = useDeearthStore();

const {
    selectedFolder,
    checking,
    results,
    showResults,
    progress,
    showProgress
} = storeToRefs(store);

onMounted(() => {
    store.checkAndRestoreState();
});

async function selectFolder() {
    if (checking.value) return;
    try {
        const selected = await Dialogs.OpenFile({
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
            Title: t('deearth.select_folder_title')
        });

        if (selected && selected !== '') {
            store.setSelectedFolder(selected);
            message.success(t('deearth.select_folder_success', { path: selected }));
        }
    } catch (error) {
        console.error('选择文件夹失败:', error);
        notifyError(t('deearth.select_folder_failed'), error);
    }
}

async function handleCheck() {
    if (checking.value) return;
    if (!selectedFolder.value) {
        message.warning(t('deearth.please_select_folder'));
        return;
    }

    store.startCheck();

    try {
        const result = (await CheckMods(selectedFolder.value)) as unknown as ModCheckResult[];
        const filteredCount = result.filter(r => r.clientSide === 'required' || r.clientSide === 'optional').length;
        message.success(t('deearth.check_complete', { total: result.length, filtered: filteredCount }));
        store.completeCheck({ results: result, filteredCount, movedCount: result.filter(r => r.moved).length });
    } catch (error: any) {
        console.error('模组检查失败:', error);
        notifyError(t('home.filter_mods_error'), error || t('deearth.connect_error'));
        store.errorCheck();
    }
}
</script>

<template>
    <div class="ui-page">
        <div class="ui-container">
            <header class="ui-page-header">
                <h1>{{ t('deearth.title') }}</h1>
            </header>

            <section class="ui-panel">
                <div class="folder-field">
                    <div class="folder-label">
                        <span class="folder-icon"><FolderOpenOutlined /></span>
                        <div class="folder-info">
                            <h2>{{ t('deearth.select_mods_folder') }}</h2>
                            <p v-if="selectedFolder" class="folder-path">{{ selectedFolder }}</p>
                            <p v-else>{{ t('deearth.please_select_folder') }}</p>
                        </div>
                    </div>
                    <a-button
                        type="default"
                        class="folder-button"
                        :disabled="checking"
                        @click="selectFolder"
                    >
                        <template #icon>
                            <FolderOpenOutlined :class="{ 'ui-mint-icon': !checking }" />
                        </template>
                        {{ t('deearth.select_mods_folder') }}
                    </a-button>
                </div>

                <div class="check-actions">
                    <a-button
                        type="primary"
                        :loading="checking"
                        @click="handleCheck"
                        :disabled="checking || !selectedFolder"
                    >
                        <template #icon>
                            <FileSearchOutlined />
                        </template>
                        {{ checking ? t('deearth.checking') : t('deearth.start_check') }}
                    </a-button>
                </div>
            </section>

            <section v-if="showProgress && checking" class="ui-panel">
                <div class="tw:mb-3 tw:text-sm tw:font-medium tw:text-slate-800">{{ t('deearth.check_progress') }}</div>
                <a-progress
                    :percent="progress.percent"
                    :status="progress.percent === 100 ? 'success' : 'active'"
                    :stroke-width="6"
                />
                <div class="check-detail tw:mt-2 tw:text-sm tw:text-slate-500">
                    {{ t('deearth.processing', { name: progress.modName, current: progress.current, total: progress.total }) }}
                </div>
            </section>

            <section v-if="showResults" class="ui-panel">
                <div class="tw:mb-4 tw:flex tw:flex-col tw:gap-1 md:tw:flex-row md:tw:items-end md:tw:justify-between">
                    <div>
                        <h2 class="tw:text-lg tw:font-semibold tw:text-slate-900">{{ t('deearth.check_results') }}</h2>
                        <p class="tw:text-sm tw:text-slate-500">{{ t('deearth.check_results_desc') }}</p>
                    </div>
                </div>

                <div v-if="results.length > 0" class="tw:overflow-x-auto">
                    <a-table
                        :dataSource="results"
                        :pagination="false"
                        :scroll="{ y: 320, x: 'max-content' }"
                        size="small"
                        :bordered="false"
                    >
                        <template #expandedRowRender="{ record }">
                            <p>{{ record.moved ? '已移入 .clientmod' : '未移动' }}</p>
                            <p v-for="error in record.errors" :key="error" class="tw:text-red-600">{{ error }}</p>
                            <MixinEvidence :details="record.mixinDetails ?? []" :coverage="record.mixinCoverage ?? []" />
                        </template>
                        <a-table-column :title="t('deearth.mod_info')" key="modInfo" :width="280">
                            <template #default="{ record }">
                                <div class="tw:min-w-0 tw:overflow-hidden">
                                    <div class="tw:truncate tw:text-sm tw:font-medium tw:text-slate-800">{{ record.filename }}</div>
                                </div>
                            </template>
                        </a-table-column>
                        <a-table-column title="Mixin 静态检查" key="mixins" :width="210">
                            <template #default="{ record }">
                                <div>{{ record.mixinDetails?.filter((d: any) => d.parsed).length ?? 0 }} / {{ record.mixinCoverage?.reduce((n: number, c: any) => n + c.declared, 0) ?? 0 }} 类已解析</div>
                                <a-tag v-if="record.mixinCoverage?.some((c: any) => c.incomplete)" color="orange">扫描不完整</a-tag>
                                <a-tag v-if="record.mixinDetails?.some((d: any) => d.clientEvidence)" color="orange">有客户端证据</a-tag>
                                <div class="tw:text-xs tw:text-slate-500">展开查看证据，不等于整包端判定</div>
                            </template>
                        </a-table-column>
                        <a-table-column :title="t('deearth.mod_type')" key="type" :width="120">
                            <template #default="{ record }">
                                <a-tag v-if="record.clientSide === 'required' || record.clientSide === 'optional'" color="purple">
                                    {{ t('deearth.client_mod') }}
                                </a-tag>
                                <a-tag v-else-if="record.serverSide === 'required' || record.serverSide === 'optional'" color="blue">
                                    {{ t('deearth.server_mod') }}
                                </a-tag>
                                <a-tag v-else color="gray">
                                    {{ t('deearth.unknown') }}
                                </a-tag>
                            </template>
                        </a-table-column>
                    </a-table>
                </div>

                <a-empty v-else :description="t('deearth.no_mods_found')" />
            </section>
        </div>
    </div>
</template>

<style scoped>
.folder-field { display: flex; align-items: center; justify-content: space-between; gap: 24px; }
.folder-label { display: flex; align-items: center; gap: 16px; min-width: 0; flex: 1; }
.folder-icon { display: grid; place-items: center; width: 44px; height: 44px; flex-shrink: 0; border-radius: 10px; font-size: 21px; background: var(--ant-color-primary-bg); color: var(--ui-icon-mint); }
.folder-info { min-width: 0; }
.folder-info h2 { margin: 0; font-size: 15px; line-height: 1.5; font-weight: 600; }
.folder-info p { margin: 6px 0 0; font-size: 13px; line-height: 1.6; color: var(--ant-color-text-secondary); overflow-wrap: anywhere; }
.folder-path { user-select: text; }
.folder-button { flex-shrink: 0; }
.check-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; padding-top: 24px; border-top: 1px solid var(--ant-color-border-secondary); }
.check-detail { overflow-wrap: anywhere; }
@media (max-width: 600px) {
    .folder-field { flex-direction: column; align-items: stretch; gap: 20px; }
    .check-actions > :deep(.ant-btn) { width: 100%; }
}
</style>
