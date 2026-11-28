<script lang="ts" setup>
import { onMounted } from 'vue';
import { message } from 'ant-design-vue';
import { FileSearchOutlined, FolderOpenOutlined } from '@ant-design/icons-vue';
import { Dialogs } from '@wailsio/runtime';
import { CheckMods } from '&/dex/backend/services/modcheckservice';
import { useI18n } from 'vue-i18n';
import { storeToRefs } from 'pinia';
import { useDeearthStore, type ModCheckResult } from '@/stores/deearth';
import MixinEvidence from '@/components/MixinEvidence.vue';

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
        message.error(t('deearth.select_folder_failed'));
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
        message.error(t('deearth.check_failed', { error: error?.message || t('deearth.connect_error') }));
        store.errorCheck();
    }
}
</script>

<template>
    <div class="tw:h-full tw:w-full tw:overflow-y-auto tw:p-6">
        <div class="tw:mx-auto tw:flex tw:w-full tw:max-w-5xl tw:flex-col tw:gap-6">
            <div>
                <h1 class="tw:text-2xl tw:font-semibold tw:text-slate-900">{{ t('deearth.title') }}</h1>
                <p class="tw:mt-1 tw:text-sm tw:text-slate-500">{{ t('deearth.subtitle') }}</p>
            </div>

            <section class="tw:rounded-xl tw:border tw:border-slate-200 tw:bg-white tw:p-5 tw:shadow-sm">
                <div class="tw:rounded-lg tw:border tw:border-slate-200 tw:bg-slate-50 tw:p-4">
                    <div class="tw:mb-3 tw:text-sm tw:font-medium tw:text-slate-800">{{ t('deearth.select_mods_folder') }}</div>
                    <a-button
                        type="default"
                        size="large"
                        block
                        :disabled="checking"
                        @click="selectFolder"
                    >
                        <template #icon>
                            <FolderOpenOutlined />
                        </template>
                        {{ t('deearth.select_mods_folder') }}
                    </a-button>
                    <div v-if="selectedFolder" class="tw:mt-3 tw:rounded-lg tw:border tw:border-slate-200 tw:bg-white tw:p-3 tw:text-sm tw:text-slate-600">
                        <span class="tw:font-medium">{{ t('deearth.selected') }}:</span> {{ selectedFolder }}
                    </div>
                </div>

                <div class="tw:mt-4 tw:flex tw:flex-wrap tw:gap-3">
                    <a-button
                        type="primary"
                        size="large"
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

            <section v-if="showProgress && checking" class="tw:rounded-xl tw:border tw:border-slate-200 tw:bg-white tw:p-5 tw:shadow-sm">
                <div class="tw:mb-3 tw:text-sm tw:font-medium tw:text-slate-800">{{ t('deearth.check_progress') }}</div>
                <a-progress
                    :percent="progress.percent"
                    :status="progress.percent === 100 ? 'success' : 'active'"
                />
                <div class="tw:mt-2 tw:text-sm tw:text-slate-500">
                    {{ t('deearth.processing', { name: progress.modName, current: progress.current, total: progress.total }) }}
                </div>
            </section>

            <section v-if="showResults" class="tw:rounded-xl tw:border tw:border-slate-200 tw:bg-white tw:p-5 tw:shadow-sm">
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
                        :bordered="true"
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
