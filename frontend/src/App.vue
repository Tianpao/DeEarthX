<script lang="ts" setup>
import { ref, provide, onMounted, onUnmounted } from 'vue';
import type { ThemeConfig } from 'antdv-next';
import { useMenu } from '@/composables/useMenu';
import { useDragDrop } from '@/composables/useDragDrop';
import { useSettingStore } from '@/stores';
import TitleBar from '@/components/TitleBar.vue';
import { useTaskEvents } from '@/composables/useTaskProcessor';
import { useDownloadEvents } from '@/composables/useDownload';
import ProductionOrb from '@/components/ProductionOrb.vue';

useTaskEvents();
useDownloadEvents();

const { selectedKeys, menuItems, handleMenuClick, route } = useMenu();
const { droppedFilePaths, clearDroppedFile, setupDragDropListener, cleanup: cleanupDragDrop } = useDragDrop();
const settingStore = useSettingStore();

provide("droppedFilePaths", droppedFilePaths);
provide("clearDroppedFile", clearDroppedFile);

onMounted(async () => {
    await setupDragDropListener();
    settingStore.initialize();
});

onUnmounted(() => {
    cleanupDragDrop();
});

const theme = ref<ThemeConfig>({
    cssVar: true,
    hashed: false,
    token: {
        colorPrimary: '#67eac3',
        borderRadius: 8,
        fontFamily: '"Plus Jakarta Sans", "Noto Sans SC", "Microsoft YaHei", sans-serif',
        fontFamilyCode: '"JetBrains Mono", "Cascadia Code", monospace',
    },
    components: {
        Menu: {
            itemActiveBg: 'var(--ant-color-primary-bg)',
            itemSelectedBg: 'var(--ant-color-primary-bg)',
            itemSelectedColor: 'var(--ant-color-primary)',
        }
    }
});
</script>

<template>
    <a-style-provider layer>
        <a-config-provider :theme="theme">
            <a-app>
                <div class="tw:h-screen tw:w-screen tw:flex tw:flex-col tw:overflow-hidden">
                    <!-- 自定义标题栏 -->
                    <TitleBar />

                    <!-- 主体内容区域 -->
                    <div class="tw:flex tw:flex-1 tw:overflow-hidden">
                        <!-- 侧边菜单 -->
                        <a-menu
                            id="menu"
                            class="tw:shadow-lg tw:z-20"
                            style="width: 180px; flex-shrink: 0;"
                            :selectedKeys="selectedKeys"
                            mode="inline"
                            :items="menuItems"
                            @click="handleMenuClick"
                        />

                        <!-- 内容区域 -->
                        <div class="tw:flex-1 tw:overflow-hidden tw:relative tw:bg-gradient-to-br tw:from-slate-50 tw:via-blue-50 tw:to-indigo-50">
                            <router-view v-slot="{ Component }">
                                <component :is="Component" :key="route.path" class="tw:w-full tw:h-full tw:absolute tw:top-0 tw:left-0" />
                            </router-view>
                        </div>
                    </div>
                    <ProductionOrb />
                </div>
            </a-app>
        </a-config-provider>
    </a-style-provider>
</template>

<style>
@import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@500;600&family=Noto+Sans+SC:wght@400;500;600;700&family=Plus+Jakarta+Sans:wght@400;500;600;700;800&display=swap');

/* 禁止选择文本的样式 */
h1,
li,
p,
span {
    -webkit-user-select: none;
    -moz-user-select: none;
    -ms-user-select: none;
    user-select: none;
}

/* 禁止拖拽图片 */
img {
    -webkit-user-drag: none;
    -moz-user-drag: none;
    -ms-user-drag: none;
}

/* 菜单项悬停效果优化 */
#menu .ant-menu-item {
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    border-radius: 8px;
}

#menu .ant-menu-item:hover {
    transform: translateX(4px);
    background: var(--ant-color-primary-bg);
}

#menu .ant-menu-item-selected {
    background: var(--ant-color-primary-bg);
    color: var(--ant-color-primary);
    box-shadow: none;
}

#menu .ant-menu-item-selected .anticon {
    color: var(--ant-color-primary);
}

/* 滚动条美化 */
::-webkit-scrollbar {
    width: 8px;
    height: 8px;
}

::-webkit-scrollbar-track {
    background: #f1f5f9;
    border-radius: 4px;
}

::-webkit-scrollbar-thumb {
    background: linear-gradient(180deg, #94a3b8 0%, #64748b 100%);
    border-radius: 4px;
    transition: all 0.3s ease;
}

::-webkit-scrollbar-thumb:hover {
    background: linear-gradient(180deg, #64748b 0%, #475569 100%);
}
</style>
