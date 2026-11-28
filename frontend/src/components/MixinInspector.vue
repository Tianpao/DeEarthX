<script setup lang="ts">
import { computed, ref } from 'vue';
import { message } from 'ant-design-vue';
import { FileSearchOutlined } from '@ant-design/icons-vue';
import { Dialogs } from '@wailsio/runtime';
import { InspectMixins, MoveInspectedMods } from '&/dex/backend/services/modcheckservice';

interface MixinClassInspection {
    config: string;
    className: string;
    side: string;
    environment: string;
    registered: boolean;
    targets: string[];
    clientReferences: string[];
    remapDisabled: boolean;
    hasRefmap: boolean;
    status: string;
    reason: string;
}

interface ModMixinInspection {
    filename: string;
    filePath: string;
    details: MixinClassInspection[];
}

const props = defineProps<{ checking: boolean }>();
const emit = defineEmits<{ busy: [value: boolean] }>();
const loading = ref(false);
const results = ref<ModMixinInspection[]>([]);
const inspectedFolder = ref('');
const hasResults = ref(false);
const query = ref('');
const errorMessage = ref('');
const selected = ref<string[]>([]);
const moved = ref<string[]>([]);

const statuses: Record<string, { label: string; color: string }> = {
    isolated: { label: '存在隔离证据', color: 'blue' },
    risk: { label: '存在风险证据', color: 'red' },
    unknown: { label: '无法判定', color: 'orange' },
    no_evidence: { label: '未发现相关证据（不代表服务端安全）', color: 'default' },
};

function statusInfo(status: string) {
    return statuses[status] ?? { label: '无法判定', color: 'orange' };
}

function environmentLabel(value: string) {
    const labels: Record<string, string> = {
        client: '客户端', server: '服务端', common: '通用',
        both: '双端', '*': '所有环境', unknown: '未知',
    };
    return value ? (labels[value] ? labels[value] + '（' + value + '）' : value) : '未知 / 未声明';
}

const filteredResults = computed(() => {
    const needle = query.value.trim().toLowerCase();
    return results.value.flatMap(mod => {
        const details = mod.details ?? [];
        if (!needle || [mod.filename, mod.filePath].some(value => (value ?? '').toLowerCase().includes(needle))) {
            return [{ ...mod, details }];
        }
        const matches = details.filter(detail =>
            [detail.className, ...(detail.targets ?? [])].some(value => (value ?? '').toLowerCase().includes(needle)),
        );
        return matches.length ? [{ ...mod, details: matches }] : [];
    });
});

async function moveSelected() {
    if (!selected.value.length || loading.value || props.checking) return;
    loading.value = true;
    emit('busy', true);
    const filenames = [...selected.value];
    try {
        const result = await MoveInspectedMods(inspectedFolder.value, filenames);
        message.info(`移动成功 ${result.success} 个，失败 ${result.error} 个，跳过 ${result.skipped} 个`);
        if (result.error === 0 && result.skipped === 0 && result.success === filenames.length) {
            moved.value.push(...filenames);
        } else {
            // Reconcile successful moves using a fresh read instead of claiming all succeeded.
            const remaining = await InspectMixins(inspectedFolder.value);
            const names = new Set((remaining ?? []).map(mod => mod.filename));
            moved.value.push(...filenames.filter(name => !names.has(name)));
        }
        selected.value = [];
    } catch (error) {
        message.error('移动失败：' + String(error));
    } finally {
        loading.value = false;
        emit('busy', false);
    }
}

async function inspectMixins() {
    if (props.checking || loading.value) return;
    loading.value = true;
    emit('busy', true);
    let folder = '';
    try {
        folder = await Dialogs.OpenFile({
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
            Title: '选择要只读检查 Mixin class 的模组目录',
        });
        if (!folder) return;
        errorMessage.value = '';
        hasResults.value = false;
        results.value = [];
        selected.value = [];
        moved.value = [];
        query.value = '';
        inspectedFolder.value = folder;
        const inspection = await InspectMixins(folder);
        results.value = (inspection ?? []).map(mod => ({
            ...mod,
            details: (mod.details ?? []).map(detail => ({
                ...detail,
                targets: detail.targets ?? [],
                clientReferences: detail.clientReferences ?? [],
            })),
        }));
        hasResults.value = true;
        message.success('Mixin class 只读检查完成，不会移动模组文件');
    } catch (error: unknown) {
        const reason = error instanceof Error ? error.message : String(error);
        if (folder) {
            errorMessage.value = 'Mixin class 只读检查失败：' + reason;
        }
        message.error('Mixin class 只读检查失败：' + reason);
    } finally {
        loading.value = false;
        emit('busy', false);
    }
}
</script>

<template>
    <section class="tw:rounded-xl tw:border tw:border-slate-200 tw:bg-white tw:p-5 tw:shadow-sm">
        <div class="tw:mb-4 tw:flex tw:flex-wrap tw:items-start tw:justify-between tw:gap-3">
            <div>
                <h2 class="tw:text-lg tw:font-semibold tw:text-slate-900">Mixin class 检查与移动</h2>
                <p class="tw:mt-1 tw:text-sm tw:text-slate-500">先检查目标类和引用，再勾选确认要移出的模组；移入原目录的 .clientmod，移动的是整个 JAR，不是单个 class。</p>
            </div>
            <a-button :loading="loading" :disabled="checking || loading" @click="inspectMixins">
                <template #icon><FileSearchOutlined /></template>
                检查 Mixin class（只读）
            </a-button>
        </div>
        <a-alert
            type="warning"
            show-icon
            message="检查结果仅反映静态证据，不是服务端安全认证。"
            description="no_evidence 表示未发现相关证据，不表示服务端安全；隔离证据也不保证整个模组可在服务端运行。未知 class、空配置或未注册项请结合原因判断。"
        />
        <div v-if="inspectedFolder" class="tw:mt-3 tw:break-all tw:text-sm tw:text-slate-600">检查目录：{{ inspectedFolder }}</div>
        <a-alert v-if="errorMessage" class="tw:mt-3" type="error" show-icon :message="errorMessage" />
        <a-spin :spinning="loading" tip="正在选择目录或只读分析 Mixin class…">
            <div class="tw:mt-4">
                <template v-if="hasResults">
                    <a-input v-model:value="query" allow-clear placeholder="检索 mod 文件名 / 路径、class 或 target" aria-label="检索 Mixin 检查结果" />
                    <p class="tw:my-3 tw:text-sm tw:text-slate-500">共 {{ results.length }} 个模组，当前匹配 {{ filteredResults.length }} 个；展开查看每个 class 的证据。</p>
                    <a-popconfirm title="确认将选中的整个模组 JAR 移入 .clientmod？" @confirm="moveSelected">
                        <a-button danger class="tw:mb-3" :disabled="!selected.length || loading || checking">移动选中模组（{{ selected.length }}）</a-button>
                    </a-popconfirm>
                    <a-collapse v-if="filteredResults.length" :key="inspectedFolder">
                        <a-collapse-panel v-for="(mod, modIndex) in filteredResults" :key="mod.filePath + ':' + modIndex">
                            <template #header>
                                <a-checkbox :checked="selected.includes(mod.filename)" :disabled="loading || checking || moved.includes(mod.filename)" @click.stop @change="(event: any) => { selected = event.target.checked ? [...selected, mod.filename] : selected.filter(name => name !== mod.filename) }" />
                                <a-tag v-if="moved.includes(mod.filename)" color="green">已移入 .clientmod</a-tag>
                                <span class="tw:break-all">{{ mod.filename || '未知模组' }}（{{ mod.details.length }} 项）</span>
                            </template>
                            <div class="tw:mb-3 tw:break-all tw:text-xs tw:text-slate-500">{{ mod.filePath || '路径未知' }}</div>
                            <a-empty v-if="!mod.details.length" description="没有可展示的 Mixin class 记录；不能据此判定服务端安全。" />
                            <article v-for="(detail, index) in mod.details" :key="index" class="tw:mb-4 tw:rounded-lg tw:border tw:border-slate-200 tw:p-4">
                                <div class="tw:mb-3 tw:flex tw:flex-wrap tw:items-center tw:gap-2">
                                    <strong class="tw:break-all">{{ detail.className || '未知 class / 空配置记录' }}</strong>
                                    <a-tag :color="statusInfo(detail.status).color">{{ statusInfo(detail.status).label }} · {{ detail.status || 'unknown' }}</a-tag>
                                </div>
                                <a-descriptions size="small" bordered :column="1">
                                    <a-descriptions-item label="配置文件"><span class="tw:break-all">{{ detail.config || '无配置 / 配置为空' }}</span></a-descriptions-item>
                                    <a-descriptions-item label="配置分组（side）">{{ environmentLabel(detail.side) }}</a-descriptions-item>
                                    <a-descriptions-item label="是否已注册">{{ detail.registered ? '已注册' : '未注册' }}</a-descriptions-item>
                                    <a-descriptions-item label="注册环境">{{ environmentLabel(detail.environment) }}</a-descriptions-item>
                                    <a-descriptions-item label="Refmap">{{ detail.hasRefmap ? '有 refmap 声明' : '无 refmap 声明' }}</a-descriptions-item>
                                    <a-descriptions-item label="Remap">{{ detail.remapDisabled ? '已禁用（remap=false）' : '未检测到禁用 remap' }}</a-descriptions-item>
                                    <a-descriptions-item label="目标 class（targets）">
                                        <ul v-if="detail.targets?.length" class="tw:m-0 tw:list-inside tw:list-disc tw:p-0">
                                            <li v-for="(target, targetIndex) in detail.targets" :key="targetIndex" class="tw:break-all">{{ target }}</li>
                                        </ul>
                                        <span v-else>未发现目标 / 未知</span>
                                    </a-descriptions-item>
                                    <a-descriptions-item label="客户端引用">
                                        <ul v-if="detail.clientReferences?.length" class="tw:m-0 tw:list-inside tw:list-disc tw:p-0">
                                            <li v-for="(reference, referenceIndex) in detail.clientReferences" :key="referenceIndex" class="tw:break-all">{{ reference }}</li>
                                        </ul>
                                        <span v-else>未发现客户端引用（不代表服务端安全）</span>
                                    </a-descriptions-item>
                                    <a-descriptions-item label="判定原因"><span class="tw:whitespace-pre-wrap tw:break-words">{{ detail.reason || '未提供原因，不能据此判定服务端安全。' }}</span></a-descriptions-item>
                                </a-descriptions>
                            </article>
                        </a-collapse-panel>
                    </a-collapse>
                    <a-empty v-else :description="results.length ? '没有匹配的 mod、class 或 target' : '此目录没有返回可检查的模组记录；不代表服务端安全。'" />
                </template>
            </div>
        </a-spin>
    </section>
</template>
