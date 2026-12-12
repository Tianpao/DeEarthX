<script setup lang="ts">
import { computed } from 'vue';
import { CheckCircleFilled } from '@antdv-next/icons';
import { useI18n } from 'vue-i18n';
import type { Template } from '@/types/progress';

const props = withDefaults(defineProps<{ metadata?: Template['metadata']; selected?: boolean }>(), {
    selected: undefined
});
const { t } = useI18n();
const name = computed(() => props.metadata?.name ?? t('home.template_official_loader'));
const description = computed(() => props.metadata?.description ?? t('home.template_official_loader_desc'));
</script>

<template>
    <component :is="selected === undefined ? 'article' : 'button'" class="template-card" :aria-pressed="selected">
        <span class="heading">
            <span class="tw:truncate" :title="name">{{ name }}</span>
            <span v-if="metadata?.version" class="version tw:truncate" :title="metadata.version">{{ metadata.version }}</span>
            <CheckCircleFilled v-if="selected" class="check" />
        </span>
        <span class="description tw:line-clamp-2" :title="description">{{ description }}</span>
        <span v-if="metadata" class="meta">
            <span class="tw:truncate" :title="metadata.author">{{ t('template.author') }}: {{ metadata.author || '—' }}</span>
            <span :title="metadata.created">{{ t('template.created') }}: {{ metadata.created }}</span>
        </span>
        <slot />
    </component>
</template>

<style scoped>
.template-card {
    display: flex; flex-direction: column; min-width: 0; gap: 12px; padding: 18px;
    border: 1px solid var(--ant-color-border-secondary); border-radius: 12px;
    background: var(--ant-color-bg-container); color: var(--ant-color-text); text-align: left;
}
button.template-card { cursor: pointer; transition: border-color .15s, background .15s; }
button.template-card:hover { border-color: var(--ant-color-primary); }
.template-card[aria-pressed=true] {
    border-color: var(--ant-color-primary); box-shadow: inset 0 0 0 1px var(--ant-color-primary);
    background: var(--ant-color-primary-bg);
}
.heading { display: flex; align-items: center; gap: 8px; font-size: 16px; font-weight: 600; }
.version { flex: none; max-width: 36%; margin-left: auto; padding: 2px 8px; border-radius: 6px; font-size: 12px; background: #dbfaf1; color: var(--ant-color-primary-text); }
.check { flex: none; color: var(--ant-color-primary-text); }
.description { font-size: 14px; line-height: 1.6; color: #63716a; overflow-wrap: anywhere; }
.meta { display: flex; flex-wrap: wrap; gap: 4px 12px; margin-top: auto; font-size: 12px; color: #63716a; overflow-wrap: anywhere; }
.meta > :first-child { flex: 1 1 74px; }
</style>
