<script setup lang="ts">
import { Button, message } from 'antdv-next';
import { CopyOutlined } from '@antdv-next/icons';
import { Clipboard } from '@wailsio/runtime';
import i18n from '@/utils/i18n';

const props = defineProps<{ title: string; description: string; hideTitle?: boolean }>();
const { t } = i18n.global;

async function copy() {
    const text = [props.title, props.description].filter(Boolean).join('\n');
    try {
        await Clipboard.SetText(text);
        message.success(t('common.copy_success'));
    } catch {
        message.error(t('common.copy_failed'));
    }
}
</script>

<template>
    <div class="error-details">
        <strong v-if="!hideTitle">{{ title }}</strong>
        <div class="error-description">{{ description }}</div>
        <Button size="small" @click.stop="copy">
            <template #icon><CopyOutlined /></template>
            {{ t('common.copy_error') }}
        </Button>
    </div>
</template>

<style scoped>
.error-details { min-width: 0; overflow-wrap: anywhere; }
.error-description { white-space: pre-wrap; overflow-y: auto; max-height: min(25vh, 180px); margin: 4px 0 10px; }
</style>
