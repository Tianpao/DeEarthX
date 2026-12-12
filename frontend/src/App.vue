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
const compactMenu = ref(window.innerWidth < 900);
const menuMedia = window.matchMedia('(max-width: 899px)');
function updateMenu(event: MediaQueryListEvent) {
    compactMenu.value = event.matches;
}

provide("droppedFilePaths", droppedFilePaths);
provide("clearDroppedFile", clearDroppedFile);

onMounted(async () => {
    menuMedia.addEventListener('change', updateMenu);
    await setupDragDropListener();
    settingStore.initialize();
});

onUnmounted(() => {
    menuMedia.removeEventListener('change', updateMenu);
    cleanupDragDrop();
});

const theme = ref<ThemeConfig>({
    cssVar: true,
    hashed: false,
    token: {
        colorPrimary: '#67eac3',
        colorPrimaryText: '#237960',
        colorLink: '#237960',
        colorBgLayout: '#f6f8f7',
        colorBgContainer: '#ffffff',
        colorBorder: '#dce4e0',
        colorBorderSecondary: '#e5e9e7',
        colorText: '#25332e',
        colorTextSecondary: '#75817b',
        borderRadius: 12,
        controlHeight: 40,
        boxShadow: 'none',
        boxShadowSecondary: 'none',
        fontFamily: '"HarmonyOS Sans", "Microsoft YaHei", sans-serif',
        fontFamilyCode: '"Cascadia Code", Consolas, monospace',
    },
    components: {
        Button: {
            primaryColor: '#174f3e',
            primaryShadow: 'none',
            defaultShadow: 'none',
        },
        Switch: {
            colorTextLightSolid: '#174f3e',
            handleShadow: 'none',
        },
        Steps: {
            colorTextLightSolid: '#174f3e',
        },
        Menu: {
            itemActiveBg: 'var(--ant-color-primary-bg)',
            itemHoverBg: 'var(--ant-color-primary-bg)',
            itemSelectedBg: 'color-mix(in srgb, var(--ant-color-primary) 24%, var(--ant-color-bg-container))',
            itemSelectedColor: 'var(--ant-color-primary-text)',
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
                            class="app-menu"
                            :inline-collapsed="compactMenu"
                            :selectedKeys="selectedKeys"
                            mode="inline"
                            :items="menuItems"
                            @click="handleMenuClick"
                        />

                        <!-- 内容区域 -->
                        <div class="app-content tw:flex-1 tw:min-w-0 tw:overflow-hidden tw:relative">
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
.app-menu, .app-content {
    --ui-icon-mint: color-mix(in srgb, var(--ant-color-primary) 28%, var(--ant-color-primary-text));
}

.app-menu .ant-menu-item:is(:hover, .ant-menu-item-selected) .anticon,
.app-content .ui-mint-icon {
    color: var(--ui-icon-mint);
}

.app-content {
    background: var(--ant-color-bg-layout);
}

.app-menu.ant-menu {
    width: 208px;
    flex-shrink: 0;
    padding: 12px 8px;
    border-inline-end: 1px solid var(--ant-color-border-secondary);
    overflow-y: auto;
    overflow-x: hidden;
    transition: width .2s ease;
}

.app-menu.ant-menu .ant-menu-item {
    width: 100%;
    margin-inline: 0;
    margin-block: 4px;
    height: 44px;
    line-height: 44px;
}

.app-menu.ant-menu-inline-collapsed {
    width: 64px;
    padding-inline: 4px;
}

.app-menu.ant-menu-inline-collapsed > .ant-menu-item {
    padding-inline: calc(50% - 8px);
}

.ui-page {
    height: 100%;
    width: 100%;
    overflow-y: auto;
    padding: clamp(20px, 3vw, 40px) clamp(16px, 3.5vw, 48px);
    color: var(--ant-color-text);
}

.ui-container {
    width: 100%;
    max-width: 1120px;
    min-width: 0;
    margin-inline: auto;
    display: flex;
    flex-direction: column;
    gap: 24px;
}

.ui-page-header {
    text-align: center;
    margin-bottom: -12px;
}

.ui-page-header h1 {
    margin: 0;
    font-size: clamp(22px, 2.2vw, 28px);
    font-weight: 600;
    letter-spacing: -.5px;
    line-height: 1.4;
}

.ui-panel {
    min-width: 0;
    padding: clamp(16px, 2.5vw, 32px);
    border: 1px solid var(--ant-color-border-secondary);
    border-radius: 12px;
    background: var(--ant-color-bg-container);
}

@media (min-width: 900px) and (max-width: 1199px) {
    .app-menu.ant-menu { width: 176px; }
}

@media (prefers-reduced-motion: reduce) {
    .app-menu.ant-menu, #menu .ant-menu-item { transition: none; }
}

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
    transition: background-color .2s ease, color .2s ease;
    border-radius: 8px;
}

/* 滚动条美化 */
::-webkit-scrollbar {
    width: 8px;
    height: 8px;
}

::-webkit-scrollbar-track {
    background: transparent;
    border-radius: 4px;
}

::-webkit-scrollbar-thumb {
    background: #cdd8d2;
    border-radius: 4px;
    transition: all 0.3s ease;
}

::-webkit-scrollbar-thumb:hover {
    background: #aabbb2;
}
</style>
