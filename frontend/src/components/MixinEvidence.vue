<script setup lang="ts">
import { computed, ref } from 'vue';
import type { MixinDetail, MixinCoverage } from '@/stores/deearth';

const props = defineProps<{ details: MixinDetail[]; coverage: MixinCoverage[] }>();
const query = ref('');
const filtered = computed(() => {
    const needle = query.value.trim().toLowerCase();
    return props.details.filter(d => [d.className, d.config, ...(d.targets ?? []), ...(d.clientReferences ?? [])].some(s => (s ?? '').toLowerCase().includes(needle)));
});
const labels: Record<string, string> = { isolated: '客户端隔离', risk: '静态风险', unknown: '待确认', no_evidence: '未发现已知证据' };
const colors: Record<string, string> = { isolated: 'blue', risk: 'red', unknown: 'orange', no_evidence: 'default' };
</script>

<template>
    <div class="tw:min-w-0 tw:whitespace-normal">
        <a-alert type="info" show-icon message="Mixin 静态证据随本次检查一起生成；未发现证据不等于服务端安全，单个 Mixin 风险不会自动移走整个模组。" />
        <div v-for="c in coverage" :key="c.config" class="tw:my-3 tw:rounded-lg tw:border tw:border-slate-200 tw:p-3">
            <strong class="tw:break-all">{{ c.config }}</strong>
            <div>声明 {{ c.declared }} 类 · 读取 {{ c.read }} 类 · 解析 {{ c.parsed }} 类 <a-tag :color="c.incomplete ? 'orange' : 'green'">{{ c.incomplete ? '扫描不完整' : '扫描完成' }}</a-tag></div>
            <div v-for="warning in c.warnings" :key="warning" class="tw:text-amber-700">{{ warning }}</div>
            <details v-if="c.unreadClasses?.length"><summary>未读取 {{ c.unreadClasses.length }} 类</summary><div v-for="name in c.unreadClasses" :key="name" class="tw:break-all">{{ name }}</div></details>
        </div>
        <a-empty v-if="!details.length" description="未提取到 Mixin 配置；不代表服务端兼容。" />
        <template v-else>
            <a-input v-model:value="query" allow-clear placeholder="在本模组中检索 class、目标、引用或配置" />
            <p class="tw:my-2 tw:text-xs tw:text-slate-500">匹配 {{ filtered.length }} / {{ details.length }} 项；点开查看逐类证据</p>
            <div class="tw:max-h-96 tw:overflow-y-auto">
                <details v-for="(d, index) in filtered" :key="d.config + ':' + index" class="tw:mb-2 tw:rounded-lg tw:border tw:border-slate-200 tw:p-3">
                    <summary class="tw:cursor-pointer tw:break-all"><a-tag :color="colors[d.status]">{{ labels[d.status] ?? d.status }}</a-tag>{{ d.className || '空配置 / 未读取到 class' }}</summary>
                    <div class="tw:mt-2 tw:flex tw:flex-wrap tw:gap-1">
                        <a-tag v-if="d.clientEvidence" color="orange">发现客户端目标 / 类型引用</a-tag>
                        <a-tag v-if="d.dynamicPlugin">动态插件</a-tag><a-tag v-if="d.optional">可选配置</a-tag>
                        <a-tag v-if="d.pseudo">@Pseudo</a-tag><a-tag v-if="d.environmentAnnotation">客户端环境注解</a-tag>
                        <a-tag v-if="d.scanIncomplete" color="orange">配置扫描不完整</a-tag><a-tag v-if="d.unmappedTargets" color="orange">intermediary 目标未映射</a-tag>
                    </div>
                    <div class="tw:break-all">配置：{{ d.config }} · {{ d.registered ? '已注册' : '未确认注册' }} · 注册环境：{{ d.environment }} · 分组：{{ d.side || '未知' }}</div>
                    <div class="tw:break-all">目标：{{ d.targets?.join(', ') || '未解析到' }}</div>
                    <div class="tw:break-all">客户端类型引用：{{ d.clientReferences?.join(', ') || '未发现已知命名空间引用' }}</div>
                    <p class="tw:mt-2 tw:mb-0">{{ d.reason }}</p>
                </details>
            </div>
        </template>
    </div>
</template>
