import { notification } from 'antdv-next';
import { h } from 'vue';
import i18n from '@/utils/i18n';
import ErrorDetails from '@/components/ErrorDetails.vue';

const { t } = i18n.global;

export function errorText(error: unknown): string {
    if (error instanceof Error) return error.message;
    if (typeof error === 'object' && error !== null) {
        if ('message' in error && typeof error.message === 'string') return error.message;
        return JSON.stringify(error, null, 2);
    }
    return String(error ?? '');
}

export function notifyError(title: string, error: unknown, type: 'error' | 'warning' = 'error') {
    const description = errorText(error);
    notification[type]({
        title,
        description: h(ErrorDetails, { title, description, hideTitle: true }),
        duration: 0
    });
}

export function packError(error: string) {
    if (error === 'jini') return { title: t('home.java_error_title'), description: `${error}\n${t('home.java_error_desc')}` };
    if (!error) return { title: t('home.unknown_error_title'), description: t('home.unknown_error_desc') };

    const kind = /network|connection|timeout/.test(error) ? 'network'
        : /file|permission|disk/.test(error) ? 'file'
        : /memory|heap/.test(error) ? 'memory' : 'backend';
    const suggestions = {
        network: ['check_network', 'check_firewall', 'retry'],
        file: ['check_disk_space', 'check_permission', 'check_file_format'],
        memory: ['increase_memory', 'close_other_apps', 'restart_application'],
        backend: ['check_backend', 'check_logs', 'contact_support']
    }[kind].map((key, i) => `${i + 1}. ${t(`home.suggestion_${key}`)}`);

    return {
        title: t(kind === 'backend' ? 'home.backend_error' : `home.${kind}_error_title`),
        description: `${t(`home.${kind}_error_desc`, { error })}\n\n${t('home.suggestions')}:\n${suggestions.join('\n')}`
    };
}
